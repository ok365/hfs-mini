//go:build !windows && !darwin

package i18n

import "os"

// DetectSystemLang 检测 Linux 系统环境变量语言（未识别回退 en）
func DetectSystemLang() string {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(env); v != "" {
			return Match(v)
		}
	}
	return "en"
}
