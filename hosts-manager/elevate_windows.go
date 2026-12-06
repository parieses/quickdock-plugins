//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// Windows 下写 hosts 需要管理员权限，而宿主快手（QuickDock）的清单是
// asInvoker——默认以普通用户启动。于是插件早期版本的写入一律被系统拒绝
// （Access is denied），界面上表现为「点了开关/保存也没反应」。
//
// 这里补一条最小提权通道：普通权限下把待写内容落到临时文件，再以 runas
// 动作重新拉起「同一个 exe」，由获得管理员权限的那个自己完成写入。
// 提权子进程只认「系统临时目录下的 qd-hosts-*.txt」+ 固定的系统 hosts 路径，
// 不接受任意目标文件，避免这条通道被当成「提权写任意文件」的原语。
const applyHostsFlag = "--apply-hosts"

// elevateTimeout 提权子进程的运行上限。只做一次几 KB 的文件写入，正常毫秒级；
// 留 60s 兜住安全软件拦截、磁盘慢这类偶发情况。用户在 UAC 框上思考的时间
// 不计入——ShellExecuteExW 在用户作出选择之后才返回。
const elevateTimeout = 60 * time.Second

var (
	modadvapi32             = syscall.NewLazyDLL("advapi32.dll")
	procOpenProcessToken    = modadvapi32.NewProc("OpenProcessToken")
	procGetTokenInformation = modadvapi32.NewProc("GetTokenInformation")

	modshell32          = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteExW = modshell32.NewProc("ShellExecuteExW")
)

const (
	tokenQuery            = 0x0008
	tokenElevationClass   = 20 // TokenElevation
	seeMaskNoCloseProcess = 0x00000040
	swHide                = 0
	errorCancelled        = 1223 // ERROR_CANCELLED：用户点了「否」
)

// shellExecuteInfoW 对应 Win32 SHELLEXECUTEINFOW。末两个句柄在原生结构里是
// union（hIcon / hMonitor），这里只用到 hProcess，按句柄宽度占位即可。
type shellExecuteInfoW struct {
	cbSize         uint32
	fMask          uint32
	hwnd           syscall.Handle
	lpVerb         *uint16
	lpFile         *uint16
	lpParameters   *uint16
	lpDirectory    *uint16
	nShow          int32
	hInstApp       syscall.Handle
	lpIDList       unsafe.Pointer
	lpClass        *uint16
	hkeyClass      syscall.Handle
	dwHotKey       uint32
	hIconOrMonitor syscall.Handle
	hProcess       syscall.Handle
}

// ErrElevationCancelled 用户在 UAC 授权框上点了取消。
var ErrElevationCancelled = errors.New("已取消管理员授权")

// isElevated 用 TokenElevation 判断当前进程是否已提权。
// 取不到令牌时保守返回 false：宁可多弹一次 UAC，也不要误判为已提权而写出
// 一句看不懂的 "Access is denied"。
func isElevated() bool {
	proc, err := syscall.GetCurrentProcess()
	if err != nil {
		return false
	}
	var tok syscall.Handle
	r, _, _ := procOpenProcessToken.Call(uintptr(proc), tokenQuery, uintptr(unsafe.Pointer(&tok)))
	if r == 0 {
		return false
	}
	defer syscall.CloseHandle(tok)

	var elevated, retLen uint32
	r, _, _ = procGetTokenInformation.Call(
		uintptr(tok), tokenElevationClass,
		uintptr(unsafe.Pointer(&elevated)), unsafe.Sizeof(elevated),
		uintptr(unsafe.Pointer(&retLen)),
	)
	if r == 0 {
		return false
	}
	return elevated != 0
}

// isPermissionErr 判断写入失败是不是「权限不足」这一类，只有这类才值得弹 UAC。
func isPermissionErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "access is denied") ||
		strings.Contains(msg, "拒绝访问") ||
		strings.Contains(msg, "permission denied")
}

// applyHostsElevated 把内容交给提权后的自己写。返回 nil 表示提权子进程退出码为 0，
// 调用方仍应回读文件确认结果。
func applyHostsElevated(content string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("取可执行文件路径失败: %w", err)
	}
	tmp, err := os.CreateTemp("", "qd-hosts-*.txt")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return fmt.Errorf("写临时文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭临时文件失败: %w", err)
	}

	return runElevated(exe, []string{applyHostsFlag, tmpName}, elevateTimeout)
}

// runElevated 用 ShellExecuteExW 的 runas 动作拉起同目录 exe，并等待它结束。
func runElevated(exe string, args []string, timeout time.Duration) error {
	if err := procShellExecuteExW.Find(); err != nil {
		return fmt.Errorf("当前系统不支持提权: %v", err)
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(joinWindowsArgs(args))

	sei := shellExecuteInfoW{
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       verb,
		lpFile:       file,
		lpParameters: params,
		nShow:        swHide, // 子进程纯后台，不闪窗口
	}
	sei.cbSize = uint32(unsafe.Sizeof(sei))

	r, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&sei)))
	if r == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && uint32(errno) == errorCancelled {
			return ErrElevationCancelled
		}
		return fmt.Errorf("提权启动失败: %v", callErr)
	}
	if sei.hProcess == 0 {
		// 理论上不该发生（已请求 NOCLOSEPROCESS）；保守返回成功，由调用方核对文件内容。
		return nil
	}
	defer syscall.CloseHandle(sei.hProcess)

	ev, werr := syscall.WaitForSingleObject(sei.hProcess, uint32(timeout/time.Millisecond))
	if werr != nil {
		return fmt.Errorf("等待提权进程失败: %v", werr)
	}
	if ev == uint32(syscall.WAIT_TIMEOUT) {
		return fmt.Errorf("提权进程在 %s 内未结束", timeout)
	}
	var code uint32
	if err := syscall.GetExitCodeProcess(sei.hProcess, &code); err != nil {
		return fmt.Errorf("读取提权进程退出码失败: %v", err)
	}
	if code != 0 {
		return fmt.Errorf("提权写入失败（退出码 %d）", code)
	}
	return nil
}

// joinWindowsArgs 把参数拼成一条 Windows 命令行。含空格/制表符的参数加双引号，
// 内部的 '\\' 与 '"' 按 MSVC 规则转义，避免路径中的引号改变参数边界。
func joinWindowsArgs(args []string) string {
	parts := make([]string, 0, len(args))
	for _, a := range args {
		if a == "" || strings.ContainsAny(a, " \t") {
			parts = append(parts, `"`+quoteWindowsArg(a)+`"`)
		} else {
			parts = append(parts, quoteWindowsArg(a))
		}
	}
	return strings.Join(parts, " ")
}

// quoteWindowsArg 处理反斜杠与双引号：成对反斜杠在引号前要再加一倍。
func quoteWindowsArg(s string) string {
	var b strings.Builder
	slashes := 0
	for _, r := range s {
		if r == '\\' {
			slashes++
			continue
		}
		if r == '"' {
			b.WriteString(strings.Repeat(`\`, slashes*2+1))
			b.WriteRune(r)
			slashes = 0
			continue
		}
		b.WriteString(strings.Repeat(`\`, slashes))
		slashes = 0
		b.WriteRune(r)
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	return b.String()
}

// elevatedApplyCLI 提权子进程入口：只接受「系统临时目录下的 qd-hosts-*.txt」，
// 目标恒为系统 hosts，写完即删临时文件。绝不再提权，否则会无限弹 UAC。
func elevatedApplyCLI(tmpPath string) error {
	if !isElevated() {
		return errors.New("提权子进程未获得管理员权限")
	}
	if tmpPath == "" {
		return errors.New("缺少临时文件参数")
	}
	abs, err := filepath.Abs(tmpPath)
	if err != nil {
		return fmt.Errorf("解析临时文件路径失败: %w", err)
	}
	tmpDir, err := filepath.Abs(os.TempDir())
	if err != nil {
		return fmt.Errorf("解析临时目录失败: %w", err)
	}
	base := strings.ToLower(filepath.Base(abs))
	if !strings.HasPrefix(base, "qd-hosts-") || !strings.HasSuffix(base, ".txt") ||
		!strings.HasPrefix(strings.ToLower(abs), strings.ToLower(tmpDir)) {
		return fmt.Errorf("拒绝写入：临时文件不符合预期（%s）", abs)
	}

	data, err := os.ReadFile(abs)
	if err != nil {
		return fmt.Errorf("读取待写内容失败: %w", err)
	}
	_ = os.Remove(abs)

	if err := writeHostsFileDirect(hostsPath(), string(data)); err != nil {
		return fmt.Errorf("写入 hosts 失败: %w", err)
	}
	return nil
}
