//go:build darwin

package i18n

import (
	"os"
	"os/exec"
	"strings"
)

// DetectSystemLang 读取 macOS 系统首选语言
func DetectSystemLang() string {
	if out, err := exec.Command("defaults", "read", "-g", "AppleLocale").Output(); err == nil {
		if tag := strings.TrimSpace(string(out)); tag != "" {
			return Match(tag)
		}
	}
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(env); v != "" {
			return Match(v)
		}
	}
	return "en"
}
