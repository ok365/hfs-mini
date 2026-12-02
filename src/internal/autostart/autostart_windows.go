//go:build windows

package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const regKey = `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
const appName = "hfs-mini"

// IsEnabled 检查 Windows 注册表是否已配置开机自启
func IsEnabled() bool {
	cmd := exec.Command("reg", "query", regKey, "/v", appName)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run() == nil
}

// SetEnabled 开启或取消 Windows 开机自启
func SetEnabled(enable bool, silent bool) error {
	if !enable {
		cmd := exec.Command("reg", "delete", regKey, "/v", appName, "/f")
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		out, err := cmd.CombinedOutput()
		if err != nil && !strings.Contains(strings.ToLower(string(out)), "unable to find") {
			return err
		}
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	val := fmt.Sprintf(`"%s"`, exe)
	if silent {
		val += " --silent"
	}
	cmd := exec.Command("reg", "add", regKey, "/v", appName, "/t", "REG_SZ", "/d", val, "/f")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}
