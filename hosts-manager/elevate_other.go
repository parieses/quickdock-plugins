//go:build !windows

package main

import "errors"

// 本插件只发 Windows 包（plugin.json platforms = ["windows"]），这里仅为
// 让其他平台的 `go build ./...` 能过而留的空实现。
const applyHostsFlag = "--apply-hosts"

func isElevated() bool { return true }

func applyHostsElevated(content string) error {
	return errors.New("当前系统不支持提权写入")
}

func elevatedApplyCLI(tmpPath string) error {
	return errors.New("当前系统不支持提权写入")
}
