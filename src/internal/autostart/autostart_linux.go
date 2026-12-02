//go:build linux

package autostart

import (
	"fmt"
	"os"
	"path/filepath"
)

func desktopPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "autostart", "hfs-mini.desktop"), nil
}

// IsEnabled 检查 Linux ~/.config/autostart 是否存在自启项
func IsEnabled() bool {
	p, err := desktopPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// SetEnabled 开启或取消 Linux 开机自启
func SetEnabled(enable bool, silent bool) error {
	p, err := desktopPath()
	if err != nil {
		return err
	}
	if !enable {
		err := os.Remove(p)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	execLine := fmt.Sprintf(`"%s"`, exe)
	if silent {
		execLine += " --silent"
	}
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=hfs-mini
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, execLine)
	return os.WriteFile(p, []byte(content), 0o644)
}
