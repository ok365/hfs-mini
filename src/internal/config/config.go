package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	IPModeLocal = "local"
	IPModeAll   = "all"

	RouteModeShared    = "shared"
	RouteModeDedicated = "dedicated"

	CacheModeNone      = "none"
	CacheModeNegotiate = "negotiate"
	CacheModeStrong    = "strong"

	HTTPSModeOff    = "off"
	HTTPSModeSelf   = "self"
	HTTPSModeCustom = "custom"
	HTTPSModeACME   = "acme"
)

// RouteItem 表示一条已挂载的目录服务记录
type RouteItem struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	Prefix     string `json:"prefix"`
	Mode       string `json:"mode"` // "shared" | "dedicated"
	Port       int    `json:"port"` // 独立端口模式下期望端口
	ActualPort int    `json:"actual_port,omitempty"`
	Enabled       bool   `json:"enabled"`
	DisableIndex  bool   `json:"disable_index,omitempty"`
	HideDotfiles  bool   `json:"hide_dotfiles,omitempty"`
	DisableUpload bool   `json:"disable_upload,omitempty"`
	DisableDelete bool   `json:"disable_delete,omitempty"`
	DisableRename bool   `json:"disable_rename,omitempty"`
	Source        string `json:"source,omitempty"` // "auto" | "cli" | "manual"
	Note          string `json:"note"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at,omitempty"`
	LastStartedAt int64  `json:"last_started_at,omitempty"`
}

// MimeRule 表示自定义后缀 MIME 映射规则
type MimeRule struct {
	Ext         string `json:"ext"`
	ContentType string `json:"content_type"`
}

// HeaderRule 表示自定义 HTTP 响应头规则
type HeaderRule struct {
	Pattern string `json:"pattern"` // "*", "*.wasm", "/dist/*"
	Name    string `json:"name"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// Settings 保存全局配置项
type Settings struct {
	StartPort        int          `json:"start_port"`
	MainPort         int          `json:"main_port"`
	AdminPath        string       `json:"admin_path"`
	AdminAllowRemote bool         `json:"admin_allow_remote"`
	FileIPMode       string       `json:"file_ip_mode"` // "local" | "all"
	AutoStart        bool         `json:"auto_start"`
	SilentStart      bool         `json:"silent_start"`
	AutoStartOnPaste bool         `json:"auto_start_on_paste"`
	AutoOpenOnStart  bool         `json:"auto_open_on_start"`
	EnableCORS       bool         `json:"enable_cors"`
	CacheMode        string       `json:"cache_mode"` // "none" | "negotiate" | "strong"
	EnableSAB        bool         `json:"enable_sab"`
	EnableAccessLog    bool         `json:"enable_access_log"`
	DisableUpdateCheck bool         `json:"disable_update_check,omitempty"`
	RateLimitKB        int          `json:"rate_limit_kb"` // 0 表示不限速，单位 KB/s
	HTTPSMode        string       `json:"https_mode"`    // "off" | "self" | "custom" | "acme"
	HTTPSPort        int          `json:"https_port"`
	TLSCertFile      string       `json:"tls_cert_file"`
	TLSKeyFile       string       `json:"tls_key_file"`
	ACMEDomain       string       `json:"acme_domain"`
	ACMEEmail        string       `json:"acme_email"`
	Language         string       `json:"language"`
	CustomMIMEs      []MimeRule   `json:"custom_mimes"`
	CustomHeaders    []HeaderRule `json:"custom_headers"`
}

// Config 为持久化到 config.json 的完整配置
type Config struct {
	Settings Settings    `json:"settings"`
	Routes   []RouteItem `json:"routes"`
}

// Store 提供线程安全的配置读写与持久化
type Store struct {
	mu       sync.RWMutex
	filePath string
	data     Config
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config {
	return Config{
		Settings: Settings{
			StartPort:        3000,
			MainPort:         3000,
			AdminPath:        "/admin*/",
			AdminAllowRemote: false,
			FileIPMode:       IPModeAll,
			AutoStart:        false,
			SilentStart:      false,
			AutoStartOnPaste: false,
			AutoOpenOnStart:  false,
			EnableCORS:       true,
			CacheMode:        CacheModeNone,
			RateLimitKB:      20480,
			HTTPSMode:        HTTPSModeOff,
			HTTPSPort:        3443,
		},
		Routes: []RouteItem{},
	}
}

// LoadStore 加载或初始化配置文件（优先检测程序同级目录是否可写，否则回退至系统用户配置目录）
func LoadStore() (*Store, error) {
	return LoadStoreFrom("")
}

// LoadStoreFrom 从指定路径加载或初始化配置文件；若 customPath 为空则使用默认路径
func LoadStoreFrom(customPath string) (*Store, error) {
	var fp string
	var err error
	if strings.TrimSpace(customPath) != "" {
		fp, err = resolveCustomConfigPath(customPath)
	} else {
		fp, err = resolveConfigFilePath()
	}
	if err != nil {
		return nil, err
	}

	s := &Store{
		filePath: fp,
		data:     DefaultConfig(),
	}
	raw, err := os.ReadFile(fp)
	if err == nil && len(raw) > 0 {
		var loaded Config
		if jsonErr := json.Unmarshal(raw, &loaded); jsonErr == nil {
			s.data = normalizeConfig(loaded)
		}
	}
	_ = s.saveLocked()
	return s, nil
}

func resolveCustomConfigPath(raw string) (string, error) {
	p := strings.TrimSpace(raw)
	if strings.HasPrefix(p, "~/") || p == "~" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				p = home
			} else {
				p = filepath.Join(home, p[2:])
			}
		}
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", err
	}
	return abs, nil
}

const configFileName = "it365.janqi.com--hfs-mini.json"

func resolveConfigFilePath() (string, error) {
	if exe, err := os.Executable(); err == nil {
		if realExe, err := filepath.EvalSymlinks(exe); err == nil {
			exe = realExe
		}
		exeDir := filepath.Dir(exe)
		if !strings.Contains(exeDir, "AppTranslocation") && isDirWritable(exeDir) {
			return filepath.Join(exeDir, configFileName), nil
		}
	}

	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		cfgDir = "."
	}
	dir := filepath.Join(cfgDir, "hfs-mini")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

func isDirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".hfs-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func normalizeConfig(c Config) Config {
	def := DefaultConfig()
	if c.Settings.StartPort <= 0 || c.Settings.StartPort > 65535 {
		c.Settings.StartPort = def.Settings.StartPort
	}
	if c.Settings.MainPort <= 0 || c.Settings.MainPort > 65535 {
		c.Settings.MainPort = c.Settings.StartPort
	}
	c.Settings.AdminPath = NormalizeAdminPath(c.Settings.AdminPath)
	if c.Settings.FileIPMode != IPModeLocal && c.Settings.FileIPMode != IPModeAll {
		c.Settings.FileIPMode = IPModeAll
	}
	if c.Settings.CacheMode != CacheModeNone && c.Settings.CacheMode != CacheModeNegotiate && c.Settings.CacheMode != CacheModeStrong {
		c.Settings.CacheMode = CacheModeNone
	}
	if c.Settings.RateLimitKB < 0 {
		c.Settings.RateLimitKB = 0
	}
	if c.Settings.HTTPSMode != HTTPSModeSelf && c.Settings.HTTPSMode != HTTPSModeCustom && c.Settings.HTTPSMode != HTTPSModeACME {
		c.Settings.HTTPSMode = HTTPSModeOff
	}
	if c.Settings.HTTPSPort <= 0 || c.Settings.HTTPSPort > 65535 {
		c.Settings.HTTPSPort = 3443
	}
	if c.Settings.CustomMIMEs == nil {
		c.Settings.CustomMIMEs = []MimeRule{}
	}
	if c.Settings.CustomHeaders == nil {
		c.Settings.CustomHeaders = []HeaderRule{}
	}
	if c.Routes == nil {
		c.Routes = []RouteItem{}
	}
	for i := range c.Routes {
		if c.Routes[i].Mode != RouteModeDedicated {
			c.Routes[i].Mode = RouteModeShared
		}
		c.Routes[i].Prefix = strings.Trim(c.Routes[i].Prefix, "/")
	}
	return c
}

// NormalizeAdminPath 规范化隐藏管理路径，确保以 / 开头和结尾
func NormalizeAdminPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.Trim(p, "/")
	if p == "" {
		return "/admin*/"
	}
	return "/" + p + "/"
}

// Snapshot 返回当前配置的深拷贝快照
func (s *Store) Snapshot() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := s.data
	cp.Routes = make([]RouteItem, len(s.data.Routes))
	copy(cp.Routes, s.data.Routes)
	cp.Settings.CustomMIMEs = make([]MimeRule, len(s.data.Settings.CustomMIMEs))
	copy(cp.Settings.CustomMIMEs, s.data.Settings.CustomMIMEs)
	cp.Settings.CustomHeaders = make([]HeaderRule, len(s.data.Settings.CustomHeaders))
	copy(cp.Settings.CustomHeaders, s.data.Settings.CustomHeaders)
	return cp
}

// Update 使用回调修改配置并立即持久化
func (s *Store) Update(fn func(cfg *Config) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.data); err != nil {
		return err
	}
	s.data = normalizeConfig(s.data)
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.filePath)
}

// FilePath 返回配置文件所在路径
func (s *Store) FilePath() string {
	return s.filePath
}

// LogFilePath 返回连接日志文件所在路径（与配置文件同目录，名为 it365.janqi.com--hfs-mini.log）
func (s *Store) LogFilePath() string {
	return filepath.Join(filepath.Dir(s.filePath), "it365.janqi.com--hfs-mini.log")
}

// RuntimeStatePath 返回当前配置文件对应的运行时状态文件路径（用于 CLI stop 命令）
func (s *Store) RuntimeStatePath() string {
	return s.filePath + ".runtime.json"
}
