package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"hfs-mini/internal/config"
	"hfs-mini/internal/pathutil"
	"hfs-mini/internal/version"
)

// DirSpec 描述通过 CLI 传入的单个目录挂载规格
type DirSpec struct {
	RawPath string
	Mode    string // "shared" | "dedicated"
	Port    int    // 独立端口模式下可选指定端口
}

// Options 保存解析后的 CLI 参数与命令意图
type Options struct {
	ShowHelp    bool
	ShowVersion bool
	Command     string // "" | "stop"
	ConfigPath  string

	Port             *int
	Silent           *bool
	Open             *bool
	FileIPMode       *string // "local" | "all"
	AdminAllowRemote *bool
	HTTPSMode        *string // "off" | "self" | "custom" | "acme"
	HTTPSPort        *int
	TLSCertFile      *string
	TLSKeyFile       *string
	RateLimitKB      *int
	EnableAccessLog  *bool
	EnableCORS       *bool
	NoIndex          *bool
	CacheMode        *string // "none" | "negotiate" | "strong"

	Dirs []DirSpec
}

// RuntimeState 记录运行中实例的控制信息，供 `hfs-mini stop` 优雅退出使用
type RuntimeState struct {
	PID       int    `json:"pid"`
	MainPort  int    `json:"main_port"`
	AdminPath string `json:"admin_path"`
	Token     string `json:"token"`
}

// Parse 解析命令行参数，支持标志与目录位置参数任意混排
func Parse(args []string) (*Options, error) {
	opts := &Options{}

	needVal := func(i *int, flagName string) (string, error) {
		if *i+1 >= len(args) {
			return "", fmt.Errorf("flag %s requires a value", flagName)
		}
		*i++
		return args[*i], nil
	}

	parseIntVal := func(raw, flagName string, min, max int) (int, error) {
		v, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil || v < min || v > max {
			return 0, fmt.Errorf("invalid value %q for %s (expected %d..%d)", raw, flagName, min, max)
		}
		return v, nil
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "" {
			continue
		}

		// 支持 `--flag=value` / `-p=8080` 形式
		var eqVal string
		hasEq := false
		if strings.HasPrefix(arg, "-") {
			if idx := strings.IndexByte(arg, '='); idx > 0 {
				eqVal = arg[idx+1:]
				arg = arg[:idx]
				hasEq = true
			}
		}

		readVal := func(flagName string) (string, error) {
			if hasEq {
				return eqVal, nil
			}
			return needVal(&i, flagName)
		}

		switch arg {
		case "-h", "--help":
			opts.ShowHelp = true
		case "-v", "--version":
			opts.ShowVersion = true
		case "--stop", "--quit":
			opts.Command = "stop"
		case "-s", "--silent":
			b := true
			opts.Silent = &b
		case "--open":
			b := true
			opts.Open = &b
		case "-c", "--config":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			opts.ConfigPath = v
		case "-p", "--port":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			p, err := parseIntVal(v, arg, 1, 65535)
			if err != nil {
				return nil, err
			}
			opts.Port = &p
		case "-d", "--dir":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			spec, err := parseDirSpec(v, config.RouteModeShared)
			if err != nil {
				return nil, err
			}
			opts.Dirs = append(opts.Dirs, spec)
		case "--dedicated":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			spec, err := parseDirSpec(v, config.RouteModeDedicated)
			if err != nil {
				return nil, err
			}
			opts.Dirs = append(opts.Dirs, spec)
		case "--local":
			m := config.IPModeLocal
			opts.FileIPMode = &m
		case "--lan":
			m := config.IPModeAll
			opts.FileIPMode = &m
		case "--allow-remote":
			b := true
			opts.AdminAllowRemote = &b
		case "--no-remote":
			b := false
			opts.AdminAllowRemote = &b
		case "--https":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			mode := strings.ToLower(strings.TrimSpace(v))
			switch mode {
			case config.HTTPSModeOff, config.HTTPSModeSelf, config.HTTPSModeCustom, config.HTTPSModeACME:
				opts.HTTPSMode = &mode
			default:
				return nil, fmt.Errorf("invalid --https mode %q (expected off, self, custom, acme)", v)
			}
		case "--https-port":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			p, err := parseIntVal(v, arg, 1, 65535)
			if err != nil {
				return nil, err
			}
			opts.HTTPSPort = &p
		case "--cert":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			opts.TLSCertFile = &v
		case "--key":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			opts.TLSKeyFile = &v
		case "--rate-limit":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			kb, err := parseIntVal(v, arg, 0, 10000000)
			if err != nil {
				return nil, err
			}
			opts.RateLimitKB = &kb
		case "--log":
			b := true
			opts.EnableAccessLog = &b
		case "--no-log":
			b := false
			opts.EnableAccessLog = &b
		case "--cors":
			b := true
			opts.EnableCORS = &b
		case "--no-cors":
			b := false
			opts.EnableCORS = &b
		case "--no-index":
			b := true
			opts.NoIndex = &b
		case "--cache":
			v, err := readVal(arg)
			if err != nil {
				return nil, err
			}
			mode := strings.ToLower(strings.TrimSpace(v))
			switch mode {
			case config.CacheModeNone, config.CacheModeNegotiate, config.CacheModeStrong:
				opts.CacheMode = &mode
			default:
				return nil, fmt.Errorf("invalid --cache mode %q (expected none, negotiate, strong)", v)
			}
		default:
			if strings.HasPrefix(arg, "-") {
				return nil, fmt.Errorf("unknown flag: %s (run with --help for usage)", arg)
			}
			if opts.Command == "" && len(opts.Dirs) == 0 && (arg == "stop" || arg == "quit") {
				if _, statErr := os.Stat(arg); statErr != nil {
					opts.Command = "stop"
					continue
				}
			}
			spec, err := parseDirSpec(arg, config.RouteModeShared)
			if err != nil {
				return nil, err
			}
			opts.Dirs = append(opts.Dirs, spec)
		}
	}

	// 若同时传入 --cert 与 --key 且未显式指定 --https，自动启用 custom HTTPS
	if opts.HTTPSMode == nil && (opts.TLSCertFile != nil || opts.TLSKeyFile != nil) {
		m := config.HTTPSModeCustom
		opts.HTTPSMode = &m
	}
	return opts, nil
}

// parseDirSpec 解析目录挂载规格：支持 `<path>`、`<path>::shared`、`<path>::dedicated`、`<path>::<port>`
func parseDirSpec(raw string, defaultMode string) (DirSpec, error) {
	spec := DirSpec{
		RawPath: raw,
		Mode:    defaultMode,
	}
	// 使用 `::` 分隔挂载方式，避免与 Windows 盘符 `C:\` 冲突
	if idx := strings.LastIndex(raw, "::"); idx > 0 {
		left := raw[:idx]
		right := strings.ToLower(strings.TrimSpace(raw[idx+2:]))
		spec.RawPath = left
		switch right {
		case config.RouteModeShared:
			spec.Mode = config.RouteModeShared
		case config.RouteModeDedicated:
			spec.Mode = config.RouteModeDedicated
		default:
			p, err := strconv.Atoi(right)
			if err != nil || p < 1 || p > 65535 {
				return spec, fmt.Errorf("invalid mount mode %q in %q (expected shared, dedicated, or port 1..65535)", right, raw)
			}
			spec.Mode = config.RouteModeDedicated
			spec.Port = p
		}
	}
	return spec, nil
}

// ApplyOptions 将 CLI 参数应用到配置存储中：
// - 网络/带宽/日志等显式传入的选项持久化更新
// - 目录以追加模式合并，自动去重（同路径+同模式视为已存在并启用）
func ApplyOptions(store *config.Store, opts *Options) error {
	if opts == nil {
		return nil
	}

	type resolvedDir struct {
		dir  string
		mode string
		port int
	}
	resolved := make([]resolvedDir, 0, len(opts.Dirs))
	for _, d := range opts.Dirs {
		dir, _, _, err := pathutil.ResolvePath(d.RawPath)
		if err != nil {
			return fmt.Errorf("directory %q: %w", d.RawPath, err)
		}
		resolved = append(resolved, resolvedDir{
			dir:  dir,
			mode: d.Mode,
			port: d.Port,
		})
	}

	return store.Update(func(c *config.Config) error {
		if opts.Port != nil {
			c.Settings.StartPort = *opts.Port
			c.Settings.MainPort = *opts.Port
		}
		if opts.FileIPMode != nil {
			c.Settings.FileIPMode = *opts.FileIPMode
		}
		if opts.AdminAllowRemote != nil {
			c.Settings.AdminAllowRemote = *opts.AdminAllowRemote
		}
		if opts.HTTPSMode != nil {
			c.Settings.HTTPSMode = *opts.HTTPSMode
		}
		if opts.HTTPSPort != nil {
			c.Settings.HTTPSPort = *opts.HTTPSPort
		}
		if opts.TLSCertFile != nil {
			c.Settings.TLSCertFile = *opts.TLSCertFile
		}
		if opts.TLSKeyFile != nil {
			c.Settings.TLSKeyFile = *opts.TLSKeyFile
		}
		if opts.RateLimitKB != nil {
			c.Settings.RateLimitKB = *opts.RateLimitKB
		}
		if opts.EnableAccessLog != nil {
			c.Settings.EnableAccessLog = *opts.EnableAccessLog
		}
		if opts.EnableCORS != nil {
			c.Settings.EnableCORS = *opts.EnableCORS
		}
		if opts.CacheMode != nil {
			c.Settings.CacheMode = *opts.CacheMode
		}

		// 追加并自动合并重复目录
		existingPrefixes := make([]string, 0, len(c.Routes))
		for _, rt := range c.Routes {
			existingPrefixes = append(existingPrefixes, rt.Prefix)
		}

		now := time.Now().Unix()
		for idx, rd := range resolved {
			cleanNew := filepath.Clean(rd.dir)
			matched := false
			for i := range c.Routes {
				if strings.EqualFold(filepath.Clean(c.Routes[i].Path), cleanNew) && c.Routes[i].Mode == rd.mode {
					c.Routes[i].Enabled = true
					c.Routes[i].UpdatedAt = now
					if rd.mode == config.RouteModeDedicated && rd.port > 0 {
						c.Routes[i].Port = rd.port
					}
					if opts.NoIndex != nil && *opts.NoIndex {
						c.Routes[i].DisableIndex = true
					}
					matched = true
					break
				}
			}
			if matched {
				continue
			}

			prefix := pathutil.UniquePrefix(rd.dir, existingPrefixes)
			existingPrefixes = append(existingPrefixes, prefix)
			c.Routes = append(c.Routes, config.RouteItem{
				ID:           fmt.Sprintf("%d-%d", time.Now().UnixNano(), idx),
				Path:         rd.dir,
				Prefix:       prefix,
				Mode:         rd.mode,
				Port:         rd.port,
				Enabled:      true,
				DisableIndex: opts.NoIndex != nil && *opts.NoIndex,
				Source:       "cli",
				CreatedAt:    now,
				UpdatedAt:    now,
			})
		}
		return nil
	})
}

// EnsureDefaultMount 当配置中没有任何手动/CLI 挂载目录（即首次启动或此前全部为自动挂载）时，
// 自动挂载当前目录为共享服务，并返回 (isAutoOnlyUser, mountedDir, err)。
func EnsureDefaultMount(store *config.Store) (bool, string, error) {
	snap := store.Snapshot()
	for _, rt := range snap.Routes {
		if rt.Source != "auto" {
			return false, "", nil
		}
	}

	dir := resolveDefaultMountDir()
	if dir == "" {
		return len(snap.Routes) > 0, "", nil
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return len(snap.Routes) > 0, "", nil
	}

	now := time.Now().Unix()
	cleanDir := filepath.Clean(dir)
	err = store.Update(func(c *config.Config) error {
		for _, rt := range c.Routes {
			if rt.Source != "auto" {
				return nil
			}
		}
		existingPrefixes := make([]string, 0, len(c.Routes))
		for i := range c.Routes {
			existingPrefixes = append(existingPrefixes, c.Routes[i].Prefix)
			if strings.EqualFold(filepath.Clean(c.Routes[i].Path), cleanDir) {
				c.Routes[i].Enabled = true
				c.Routes[i].UpdatedAt = now
				return nil
			}
		}
		prefix := pathutil.UniquePrefix(dir, existingPrefixes)
		c.Routes = append(c.Routes, config.RouteItem{
			ID:        fmt.Sprintf("%d-0", time.Now().UnixNano()),
			Path:      dir,
			Prefix:    prefix,
			Mode:      config.RouteModeShared,
			Enabled:   true,
			Source:    "auto",
			CreatedAt: now,
			UpdatedAt: now,
		})
		return nil
	})
	if err != nil {
		return false, "", err
	}
	return true, dir, nil
}

func resolveDefaultMountDir() string {
	wd, err := os.Getwd()
	if err == nil && wd != "" {
		if runtime.GOOS != "darwin" || (wd != "/" && !strings.Contains(wd, ".app/Contents") && !strings.Contains(wd, "AppTranslocation")) {
			return filepath.Clean(wd)
		}
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		if realExe, err := filepath.EvalSymlinks(exe); err == nil {
			exe = realExe
		}
		if runtime.GOOS == "darwin" {
			if idx := strings.Index(exe, ".app/Contents/"); idx > 0 {
				appPath := exe[:idx+4]
				if !strings.Contains(appPath, "AppTranslocation") {
					return filepath.Dir(appPath)
				}
			}
		} else {
			return filepath.Dir(exe)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return ""
}

// StopRunningInstance 向指定配置对应的运行中实例发送优雅退出请求
func StopRunningInstance(configPath string) error {
	store, err := config.LoadStoreFrom(configPath)
	if err != nil {
		return err
	}
	statePath := store.RuntimeStatePath()
	raw, err := os.ReadFile(statePath)
	if err != nil {
		return fmt.Errorf("no running HFS Mini instance found for config %s", store.FilePath())
	}

	var st RuntimeState
	if err := json.Unmarshal(raw, &st); err != nil || st.MainPort <= 0 || st.Token == "" {
		_ = os.Remove(statePath)
		return fmt.Errorf("invalid runtime state file; cleaned up %s", statePath)
	}

	url := fmt.Sprintf("http://127.0.0.1:%d%sapi/shutdown", st.MainPort, config.NormalizeAdminPath(st.AdminPath))
	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Shutdown-Token", st.Token)

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		_ = os.Remove(statePath)
		return fmt.Errorf("failed to contact instance (PID %d, port %d): %w", st.PID, st.MainPort, err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("shutdown rejected with HTTP %d", resp.StatusCode)
	}
	fmt.Printf("Stopped HFS Mini (PID %d, port %d)\n", st.PID, st.MainPort)
	return nil
}

// PrintVersion 输出版本与主页信息
func PrintVersion() {
	fmt.Printf("HFS Mini v%s (%s)\n", version.Version, version.Homepage)
}

// PrintHelp 输出 CLI 使用说明
func PrintHelp() {
	fmt.Printf(`HFS Mini v%s - Ultra-lightweight HTTP/HTTPS File Server
Homepage: %s

Usage:
  hfs-mini [options] [dir[::mode] ...]
  hfs-mini stop [-c <config>]

Commands:
  stop, quit, --stop       Gracefully stop the running instance

Directory Mounting (append & auto-deduplicate):
  <dir>                    Mount directory in shared port mode (default)
  <dir>::shared            Explicitly mount in shared port mode
  <dir>::dedicated         Mount with an auto-assigned dedicated port
  <dir>::<port>            Mount with a dedicated port (auto-increments if busy)
  -d, --dir <spec>         Add directory (repeatable, same syntax as above)
  --dedicated <spec>       Add directory in dedicated port mode (repeatable)

General Options:
  -c, --config <path>      Use a custom config JSON file
  -p, --port <port>        Main HTTP port (auto-increments if occupied)
  -s, --silent             Start silently in system tray (do not open browser)
      --open               Open Admin Panel in browser on startup
  -v, --version            Show version information and exit
  -h, --help               Show this help message and exit

Network, Security & Transfer Options:
      --local              Show/bind localhost links only
      --lan                Expose LAN links (all interfaces)
      --allow-remote       Allow remote access to Admin Panel
      --no-remote          Restrict Admin Panel to localhost only
      --https <mode>       HTTPS mode: off | self | custom | acme
      --https-port <port>  HTTPS listening port (default: 3443)
      --cert <path>        TLS certificate file (.crt/.pem)
      --key <path>         TLS private key file (.key)
      --rate-limit <KB/s>  Download speed limit in KB/s (0 = unlimited)
      --log / --no-log     Enable or disable access log file
      --cors / --no-cors   Enable or disable CORS headers
      --no-index           Always show directory listing instead of index.html
      --cache <mode>       HTTP cache mode: none | negotiate | strong

Examples:
  hfs-mini D:\share
  hfs-mini -p 8080 -s D:\docs D:\media::8081
  hfs-mini -c D:\hfs\work.json --lan --rate-limit 2048 --log D:\release
  hfs-mini stop -c D:\hfs\work.json
`, version.Version, version.Homepage)
}
