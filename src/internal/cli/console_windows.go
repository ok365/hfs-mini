//go:build windows

package cli

import (
	"os"
	"syscall"
)

const attachParentProcess = ^uintptr(0) // ATTACH_PARENT_PROCESS (-1)

// AttachParentConsole 在从 cmd/PowerShell 启动时附加父进程控制台以输出 CLI 文本；
// 若通过资源管理器双击启动（无父控制台），静默忽略且不弹出黑框。
func AttachParentConsole() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attachConsole := kernel32.NewProc("AttachConsole")
	r1, _, _ := attachConsole.Call(attachParentProcess)
	if r1 == 0 {
		return false
	}

	if out, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout = out
		os.Stderr = out
	}
	return true
}
