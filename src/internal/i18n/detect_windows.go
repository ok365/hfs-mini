//go:build windows

package i18n

import (
	"syscall"
	"unsafe"
)

// DetectSystemLang 通过 Windows API GetUserDefaultLocaleName 获取当前系统界面语言
func DetectSystemLang() string {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	proc := kernel32.NewProc("GetUserDefaultLocaleName")
	buf := make([]uint16, 85)
	ret, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret > 0 {
		tag := syscall.UTF16ToString(buf)
		if tag != "" {
			return Match(tag)
		}
	}
	return "en"
}
