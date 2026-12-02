package pathutil

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// CleanPath 兼容双引号/单引号、file:// URL、~ 家目录以及 Windows 下正斜杠、WSL(/mnt/c/)、Git Bash(/c/) 路径
func CleanPath(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		s = s[1 : len(s)-1]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	// 处理 file:// URL
	if strings.HasPrefix(strings.ToLower(s), "file://") {
		if u, err := url.Parse(s); err == nil && u.Scheme == "file" {
			p := u.Path
			if runtime.GOOS == "windows" && len(p) >= 3 && p[0] == '/' && p[2] == ':' {
				p = p[1:]
			} else if runtime.GOOS == "windows" && u.Host != "" {
				// UNC 路径 file://server/share/path
				p = `\\` + u.Host + filepath.FromSlash(p)
			}
			s = p
		}
	}

	// 展开 ~ 家目录
	if s == "~" || strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if s == "~" {
				s = home
			} else {
				s = filepath.Join(home, s[2:])
			}
		}
	}

	// Windows 下兼容 WSL (/mnt/c/...) 与 Git Bash (/c/...) 路径
	if runtime.GOOS == "windows" {
		if len(s) >= 6 && strings.HasPrefix(strings.ToLower(s), "/mnt/") && isASCIIAlpha(s[5]) && (len(s) == 6 || s[6] == '/') {
			drive := strings.ToUpper(string(s[5]))
			rest := ""
			if len(s) > 6 {
				rest = s[6:]
			}
			s = drive + ":" + rest
		} else if len(s) >= 2 && s[0] == '/' && isASCIIAlpha(s[1]) && (len(s) == 2 || s[2] == '/') {
			drive := strings.ToUpper(string(s[1]))
			rest := ""
			if len(s) > 2 {
				rest = s[2:]
			}
			s = drive + ":" + rest
		}
	}

	return filepath.Clean(s)
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// ResolvePath 解析输入路径，若为文件则取其父级目录并记录文件名
func ResolvePath(raw string) (dir string, fileName string, isFile bool, err error) {
	cleaned := CleanPath(raw)
	if cleaned == "" || cleaned == "." {
		return "", "", false, fmt.Errorf("empty path")
	}
	info, err := os.Stat(cleaned)
	if err != nil {
		return "", "", false, err
	}
	if !info.IsDir() {
		return filepath.Dir(cleaned), filepath.Base(cleaned), true, nil
	}
	return cleaned, "", false, nil
}

// FindAvailablePort 从 startPort 开始递增探测可用的 TCP 端口，避开 usedPorts
func FindAvailablePort(startPort int, usedPorts map[int]bool) int {
	if startPort <= 0 || startPort > 65535 {
		startPort = 3000
	}
	for p := startPort; p <= 65535; p++ {
		if usedPorts != nil && usedPorts[p] {
			continue
		}
		if IsPortFree(p) {
			return p
		}
	}
	// 回退从 3000 重新扫一遍
	for p := 3000; p < startPort; p++ {
		if usedPorts != nil && usedPorts[p] {
			continue
		}
		if IsPortFree(p) {
			return p
		}
	}
	return startPort
}

// IsPortFree 检查指定 TCP 端口当前是否空闲可用
func IsPortFree(port int) bool {
	if port <= 0 || port > 65535 {
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// UniquePrefix 根据目录名生成不重名的路由前缀，重名自动加 -2, -3...
func UniquePrefix(dirPath string, existing []string) string {
	base := filepath.Base(dirPath)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == string(filepath.Separator) || strings.HasSuffix(base, ":") {
		base = "root"
	}
	// 替换路径分隔符等不安全字符
	base = strings.ReplaceAll(base, "/", "-")
	base = strings.ReplaceAll(base, "\\", "-")

	used := make(map[string]bool, len(existing))
	for _, p := range existing {
		used[strings.ToLower(strings.Trim(p, "/"))] = true
	}

	candidate := base
	if !used[strings.ToLower(candidate)] {
		return candidate
	}
	for i := 2; ; i++ {
		candidate = fmt.Sprintf("%s-%d", base, i)
		if !used[strings.ToLower(candidate)] {
			return candidate
		}
	}
}

// GetLocalIPs 返回 127.0.0.1 及本机所有可用的非回环 IPv4 地址
func GetLocalIPs() []string {
	ips := []string{"127.0.0.1"}
	seen := map[string]bool{"127.0.0.1": true}

	ifaces, err := net.Interfaces()
	if err != nil {
		return ips
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if !seen[s] {
				seen[s] = true
				ips = append(ips, s)
			}
		}
	}
	return ips
}

// OpenBrowser 使用系统默认浏览器打开指定 URL
func OpenBrowser(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

// CopyToClipboard 将文本复制到系统剪贴板
func CopyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// 使用 PowerShell Set-Clipboard 避免编码乱码
		escaped := strings.ReplaceAll(text, "'", "''")
		cmd = exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", fmt.Sprintf("Set-Clipboard -Value '%s'", escaped))
	case "darwin":
		cmd = exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
	default:
		if _, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.Command("xclip", "-selection", "clipboard")
		} else if _, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
		} else {
			cmd = exec.Command("wl-copy")
		}
		cmd.Stdin = strings.NewReader(text)
	}
	hideCmdWindow(cmd)
	return cmd.Run()
}

// RevealPath 打开系统文件浏览器并选中指定文件或目录
func RevealPath(target string) error {
	cleaned := CleanPath(target)
	if cleaned == "" {
		return fmt.Errorf("empty path")
	}
	return revealFile(cleaned)
}

// RevealExecutable 打开系统文件浏览器并选中当前可执行文件
func RevealExecutable() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if realExe, err := filepath.EvalSymlinks(exe); err == nil {
		exe = realExe
	}
	return revealFile(exe)
}

// PickFolder 调起系统原生文件夹选择框并返回选中的本地路径
func PickFolder() (string, error) {
	return pickFolderPlatform()
}
