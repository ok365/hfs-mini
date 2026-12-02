//go:build !windows

package cli

// AttachParentConsole 非 Windows 平台已自带标准输出，直接返回 true
func AttachParentConsole() bool {
	return true
}
