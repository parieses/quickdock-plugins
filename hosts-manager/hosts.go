package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func handleHostsCommand(id json.RawMessage, cmd string, input map[string]interface{}) {
	switch cmd {
	case "hosts-list":
		hostsList(id)
	case "hosts-toggle":
		hostsToggle(id, input)
	case "hosts-add":
		hostsAdd(id, input)
	case "hosts-update":
		hostsUpdate(id, input)
	case "hosts-delete":
		hostsDelete(id, input)
	case "hosts-save":
		hostsSave(id, input)
	default:
		respondError(id, -32601, "unknown hosts command: "+cmd)
	}
}

func hostsPath() string {
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows` // SystemRoot 未设置时的兜底，避免拼出相对路径误读写
	}
	return filepath.Join(root, "System32", "drivers", "etc", "hosts")
}

// uncommentHostsLine 移除一行动态 hosts 条目最前面的单个 '#' 及其后紧跟的空白，
// 恢复为可用条目。只删第一个 '#'（+ 紧随的空格/制表符），保留行内其余内容原样，
// 避免用 strings.TrimLeft(line, "# \t") 把行首有含义的 '#' 也一并剥掉。
func uncommentHostsLine(line string) string {
	s := strings.TrimLeft(line, " \t") // 去掉行首仅空白
	if strings.HasPrefix(s, "#") {
		s = s[1:] // 去掉第一个 '#'
	}
	return strings.TrimLeft(s, " \t") // 去掉 '#' 后的空白
}

// writeHostsFile 以「备份 + 原地截断写入」的方式写回 hosts。
//
// 曾经用「同目录临时文件 + os.Rename 原子替换」，但那在 Windows 上恰好是
// 最不可靠的一条路：替换 system32\drivers\etc\hosts 需要目标文件的 DELETE
// 权限，而该文件常被 Defender / DNS 客户端 / 安全软件以不允许删除的共享
// 模式打开——即使宿主已用管理员身份运行，os.Rename 仍会返回
// "rename ... hosts: Access is denied"，功能完全不可用。同仓库的
// wifi-manager 一直是 os.WriteFile 原地写，没有这个问题。
//
// 原地 O_TRUNC 只要求已有文件的 WRITE 权限，不删除、不重命名，因此原文件的
// ACL / 属性 / 硬链接全部保持不变。原子性改用 hosts.bak 兜底：hosts 通常
// 只有几 KB，写一半崩溃时可直接从备份恢复。
func writeHostsFile(path, content string) error {
	err := writeHostsFileDirect(path, content)
	if err == nil {
		return nil
	}
	// 普通权限下写系统 hosts 必然被系统拒绝（宿主清单是 asInvoker，不随宿主提权）。
	// 这里补一次 UAC：把同一份内容交给「提权后的自己」写，用户点「是」即生效。
	// 只对权限类错误弹授权框，其他错误（磁盘满、文件被独占）弹了也没用。
	if isElevated() || !isPermissionErr(err) {
		return err
	}
	if eerr := applyHostsElevated(content); eerr != nil {
		return fmt.Errorf("%w（提权写入也失败：%v）", err, eerr)
	}
	return nil
}

// writeHostsFileDirect 真正落盘的写入，不提权。提权子进程也调它。
func writeHostsFileDirect(path, content string) error {
	// 1. 备份原文件（尽力而为，失败不阻断）
	if data, rerr := os.ReadFile(path); rerr == nil {
		_ = os.WriteFile(path+".bak", data, 0644)
	}

	// 2. 只读属性兜底：部分安全软件会把 hosts 设成只读。Go 在 Windows 上的
	//    Chmod 只处理 FILE_ATTRIBUTE_READONLY，不会动 ACL，写完恢复原状。
	if fi, serr := os.Stat(path); serr == nil && fi.Mode().Perm()&0200 == 0 {
		restoreMode := fi.Mode()
		if cerr := os.Chmod(path, restoreMode|0200); cerr != nil {
			return fmt.Errorf("hosts 文件为只读且无法解除只读属性: %w", cerr)
		}
		defer func() { _ = os.Chmod(path, restoreMode) }()
	}

	// 3. 原地截断写入并落盘，不产生临时文件、不做 rename
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("打开 hosts 文件失败: %w", err)
	}
	if _, err = f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type HostsEntry struct {
	Line    int    `json:"line"`
	IP      string `json:"ip"`
	Host    string `json:"host"`
	Enabled bool   `json:"enabled"`
	Comment string `json:"comment,omitempty"`
}

func hostsList(id json.RawMessage) {
	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}

	lines := strings.Split(string(data), "\n")
	var entries []HostsEntry
	var rawLines []string

	re := regexp.MustCompile(`^\s*(#?)\s*(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}|[0-9a-fA-F]*:[0-9a-fA-F:]*)\s+(\S+)`)

	for i, line := range lines {
		rawLines = append(rawLines, line)
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)

		if trimmed == "" || strings.HasPrefix(trimmed, "#") && !re.MatchString(trimmed) {
			continue
		}

		m := re.FindStringSubmatch(trimmed)
		if len(m) >= 4 {
			entry := HostsEntry{
				Line:    i,
				IP:      m[2],
				Host:    m[3],
				Enabled: m[1] != "#",
			}
			if m[1] == "#" {
				entry.Comment = "disabled"
			}
			entries = append(entries, entry)
		}
	}

	respond(id, map[string]interface{}{
		"path":     path,
		"entries":  entries,
		"raw":      strings.Join(rawLines, "\n"),
		"elevated": isElevated(), // 前端据此提示「修改时将弹出 UAC」
	})
}

func hostsToggle(id json.RawMessage, input map[string]interface{}) {
	lv, ok := input["line"]
	if !ok {
		respondError(id, -1, "缺少 line 参数")
		return
	}
	lineIdx, _ := lv.(float64)

	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}

	lines := strings.Split(string(data), "\n")
	idx := int(lineIdx)
	if idx < 0 || idx >= len(lines) {
		respondError(id, -1, fmt.Sprintf("行号 %d 超出范围", idx))
		return
	}

	line := lines[idx]
	trimmed := strings.TrimSpace(line)

	if strings.HasPrefix(trimmed, "#") {
		lines[idx] = uncommentHostsLine(line)
	} else {
		lines[idx] = "# " + line
	}

	result := strings.Join(lines, "\n")
	if err := writeHostsFile(path, result); err != nil {
		respondError(id, -1, "写入 hosts 文件失败: "+err.Error())
		return
	}

	respond(id, map[string]interface{}{
		"success": true,
		"line":    idx,
	})
}

// validateHostPair 校验一条 hosts 映射的 ip / host。
// add 与 update 共用同一套规则，避免编辑入口绕过添加时的注入检查。
func validateHostPair(ip, host string) error {
	if ip == "" || host == "" {
		return fmt.Errorf("需要 ip 和 host 参数")
	}
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		return fmt.Errorf("无效的 IP 地址: %s", ip)
	}
	// host 不能包含换行/制表符等注入字符
	if strings.ContainsAny(host, "\n\r\t#|&") || strings.HasPrefix(host, "#") {
		return fmt.Errorf("host 包含非法字符")
	}
	// 拒绝未指定 / 组播地址等异常 DNS 指向
	if parsedIP.IsUnspecified() || parsedIP.IsMulticast() {
		return fmt.Errorf("拒绝操作：不允许的 IP 类型")
	}
	return nil
}

func hostsAdd(id json.RawMessage, input map[string]interface{}) {
	ip, _ := input["ip"].(string)
	host, _ := input["host"].(string)

	if err := validateHostPair(ip, host); err != nil {
		respondError(id, -1, err.Error())
		return
	}

	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}
	existing := string(data)
	nl := "\n"
	if strings.Contains(existing, "\r\n") {
		nl = "\r\n" // 保持与原文件一致的 Windows 行尾，避免混排 CRLF/LF
	}
	if existing != "" && !strings.HasSuffix(existing, "\n") {
		existing += nl // 追加前先确保原文件以换行结尾
	}
	existing += ip + "\t" + host + nl

	if err := writeHostsFile(path, existing); err != nil {
		respondError(id, -1, "写入 hosts 文件失败: "+err.Error())
		return
	}

	respond(id, map[string]interface{}{"success": true, "ip": ip, "host": host})
}

// lineIndex 从 input 里取行号。返回 ok=false 表示条目没有携带有效行号——
// 这类条目绝不能当成第 0 行处理（曾因此把文件头的 "# Copyright" 注释掉）。
func lineIndex(input map[string]interface{}) (int, bool) {
	v, exists := input["line"]
	if !exists {
		return 0, false
	}
	f, ok := v.(float64)
	if !ok {
		return 0, false
	}
	idx := int(f)
	if idx < 0 {
		return 0, false
	}
	return idx, true
}

// hostsUpdate 改写已有条目的 IP / 主机名，保留该行原来的启用状态。
func hostsUpdate(id json.RawMessage, input map[string]interface{}) {
	lineIdx, ok := lineIndex(input)
	if !ok {
		respondError(id, -1, "缺少有效的 line 参数")
		return
	}
	ip, _ := input["ip"].(string)
	host, _ := input["host"].(string)
	if err := validateHostPair(ip, host); err != nil {
		respondError(id, -1, err.Error())
		return
	}

	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}
	lines := strings.Split(string(data), "\n")
	if lineIdx >= len(lines) {
		respondError(id, -1, fmt.Sprintf("行号 %d 超出范围", lineIdx))
		return
	}

	old := strings.TrimSpace(lines[lineIdx])
	disabled := strings.HasPrefix(old, "#")
	// 保留原行尾的 CR（Windows 文件用 CRLF，Split 后每行留一个 \r）
	cr := ""
	if strings.HasSuffix(lines[lineIdx], "\r") {
		cr = "\r"
	}
	body := ip + "\t" + host
	if disabled {
		body = "# " + body
	}
	lines[lineIdx] = body + cr

	if err := writeHostsFile(path, strings.Join(lines, "\n")); err != nil {
		respondError(id, -1, "写入 hosts 文件失败: "+err.Error())
		return
	}
	respond(id, map[string]interface{}{"success": true, "line": lineIdx})
}

// hostsDelete 删除一条 hosts 条目所在行。
func hostsDelete(id json.RawMessage, input map[string]interface{}) {
	lineIdx, ok := lineIndex(input)
	if !ok {
		respondError(id, -1, "缺少有效的 line 参数")
		return
	}

	path := hostsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}
	lines := strings.Split(string(data), "\n")
	if lineIdx >= len(lines) {
		respondError(id, -1, fmt.Sprintf("行号 %d 超出范围", lineIdx))
		return
	}

	lines = append(lines[:lineIdx], lines[lineIdx+1:]...)
	if err := writeHostsFile(path, strings.Join(lines, "\n")); err != nil {
		respondError(id, -1, "写入 hosts 文件失败: "+err.Error())
		return
	}
	respond(id, map[string]interface{}{"success": true, "line": lineIdx})
}

func hostsSave(id json.RawMessage, input map[string]interface{}) {
	entriesRaw, ok := input["entries"].([]interface{})
	if !ok {
		respondError(id, -1, "缺少 entries 参数")
		return
	}

	path := hostsPath()
	// 读取原始 hosts 文件
	data, err := os.ReadFile(path)
	if err != nil {
		respondError(id, -1, "读取 hosts 文件失败: "+err.Error())
		return
	}
	lines := strings.Split(string(data), "\n")

	// 遍历 entries 更新 hosts 文件的行状态。
	// 没有有效行号的条目（例如前端刚 push 进去、还没写过盘的新条目）必须跳过：
	// 早期把它当第 0 行处理，会把文件头注释 "# Copyright" 反注释掉，而新条目
	// 根本没写进去。新增请走 hosts-add。
	for _, raw := range entriesRaw {
		entry, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		lineIdx, ok := lineIndex(entry)
		if !ok {
			continue
		}
		enabled, _ := entry["enabled"].(bool)
		if lineIdx >= len(lines) {
			continue
		}
		trimmed := strings.TrimSpace(lines[lineIdx])
		if enabled && strings.HasPrefix(trimmed, "#") {
			lines[lineIdx] = uncommentHostsLine(lines[lineIdx])
		} else if !enabled && !strings.HasPrefix(trimmed, "#") {
			lines[lineIdx] = "# " + lines[lineIdx]
		}
	}

	result := strings.Join(lines, "\n")
	if err := writeHostsFile(path, result); err != nil {
		respondError(id, -1, "写入 hosts 文件失败: "+err.Error())
		return
	}

	respond(id, map[string]interface{}{"success": true})
}
