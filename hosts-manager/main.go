package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"system-tools/sysutil"
)

// ---- JSON-RPC structures ----

// ID 必须是 json.RawMessage：宿主前端桥接发的是 "1700000000_ab12" 这类
// 字符串 id，用 int64 接收会让整条 json.Unmarshal 失败、请求被静默丢弃
// （UI 侧表现为 20 秒超时）。响应原样回显，宿主才能对回对应的 Promise。
type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type RPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ---- Execute params ----

type ExecuteParams struct {
	Command string                 `json:"command"`
	Input   map[string]interface{} `json:"input"`
}

func main() {
	// 提权子进程模式：`system-tools.exe --apply-hosts <临时文件>`。
	// 必须在 RPC 循环之前分流——这条路径由 ShellExecuteExW(runas) 拉起，
	// 没有 stdin/stdout 管道，走正常协议会直接卡在 ReadString 上。
	if len(os.Args) > 1 && os.Args[1] == applyHostsFlag {
		arg := ""
		if len(os.Args) > 2 {
			arg = os.Args[2]
		}
		if err := elevatedApplyCLI(arg); err != nil {
			fmt.Fprintln(os.Stderr, "apply-hosts:", err)
			os.Exit(1)
		}
		return
	}

	qdLogStart()
	defer qdLogExit()
	reader := bufio.NewReader(os.Stdin)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if qdObserveLine(line) {
			continue
		}

		var req RPCRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}

		answered = false
		func() {
			defer func() {
				if r := recover(); r != nil {
					qdLogPanic(fmt.Sprintf("hosts-manager dispatch panic: method=%s id=%s", req.Method, string(req.ID)), r)
					if !answered && len(req.ID) > 0 {
						respondError(req.ID, -32603, fmt.Sprintf("internal panic: %v", r))
					}
				}
			}()
			handleRequest(req)
		}()
	}
}

func handleRequest(req RPCRequest) {
	switch req.Method {
	case "initialize":
		respond(req.ID, map[string]interface{}{
			"status": "ready",
			"name":   "QuickDock System Tools",
		})
	case "host.ping":
		respond(req.ID, map[string]interface{}{"pong": true})
	case "plugin.execute":
		handleExecute(req)
	default:
		respondError(req.ID, -32601, "unknown method: "+req.Method)
	}
}

func handleExecute(req RPCRequest) {
	var params ExecuteParams
	if err := json.Unmarshal(req.Params, &params); err != nil {
		respondError(req.ID, -32602, "invalid params: "+err.Error())
		return
	}

	cmd := params.Command

	// 兼容前端 pluginExec 打包格式：input = {text: JSON.stringify(实际参数)}
	// 自动解包，使各 handler 能直接访问 input["ssid"]、input["port"] 等
	input := params.Input
	if textRaw, ok := input["text"].(string); ok && textRaw != "" {
		var nested map[string]interface{}
		if strings.HasPrefix(textRaw, "{") || strings.HasPrefix(textRaw, "[") {
			if err := json.Unmarshal([]byte(textRaw), &nested); err == nil {
				for k, v := range nested {
					if _, exists := input[k]; !exists {
						input[k] = v
					}
				}
			}
		}
	}

	switch {
	case strings.HasPrefix(cmd, "hosts-"):
		handleHostsCommand(req.ID, cmd, input)
	case strings.HasPrefix(cmd, "port-"):
		handlePortCommand(req.ID, cmd, input)
	case strings.HasPrefix(cmd, "wifi-"):
		handleWifiCommand(req.ID, cmd, input)
	default:
		respondError(req.ID, -32601, "unknown command: "+cmd)
	}
}

// answered 标记当前请求是否已回包，用于 dispatch 层 panic recover 避免重复回包。
var answered bool

func respond(id json.RawMessage, result interface{}) {
	defer qdFinishRequest(idToInt(id), 0, "")
	data, _ := json.Marshal(RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  mustMarshal(result),
	})
	data = append(data, '\n')
	answered = true
	os.Stdout.Write(data)
}

func respondError(id json.RawMessage, code int, msg string) {
	defer qdFinishRequest(idToInt(id), code, msg)
	data, _ := json.Marshal(RPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &RPCError{Code: code, Message: msg},
	})
	data = append(data, '\n')
	answered = true
	os.Stdout.Write(data)
}

func mustMarshal(v interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

// hiddenCmd 创建一个不弹 CMD 窗口的 exec.Command（父进程是 GUI 类型时，
// 启动 netsh/netstat/tasklist/taskkill 等控制台子进程会弹出 CMD 窗口）
// visibleCmd 创建一个正常显示的 exec.Command（用于需要显式控制台交互的命令）
func hiddenCmd(name string, arg ...string) *exec.Cmd {
	cmd := exec.Command(name, arg...)
	return sysutil.Hide(cmd)
}
