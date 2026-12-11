package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"hfs-mini/internal/autostart"
	"hfs-mini/internal/config"
	"hfs-mini/internal/i18n"
	"hfs-mini/internal/pathutil"
	"hfs-mini/internal/version"
	"hfs-mini/web"
)

var adminTemplate = template.Must(template.ParseFS(web.FS, "admin/index.html"))

// Manager 管理主聚合 HTTP 服务与所有独立端口 HTTP 服务
type Manager struct {
	store             *config.Store
	mu                sync.RWMutex
	mainPort          int
	mainServer        *http.Server
	httpsPort         int
	httpsServer       *http.Server
	acmeHTTPServer    *http.Server
	selfCertPath      string
	dedicated         map[string]*dedicatedEntry
	adminFS           http.Handler
	logger            *accessLogger
	shutdownToken     string
	updateMu          sync.RWMutex
	updateInfo        UpdateInfo
	OnSettingsChanged func(cfg config.Config)
	OnUpdateAvailable func(info UpdateInfo)
	OnQuit            func()
}

type dedicatedEntry struct {
	port   int
	server *http.Server
}

// NewManager 创建服务管理器
func NewManager(store *config.Store) *Manager {
	sub, _ := fs.Sub(web.FS, "admin")
	tokBytes := make([]byte, 16)
	_, _ = rand.Read(tokBytes)
	return &Manager{
		store:         store,
		dedicated:     make(map[string]*dedicatedEntry),
		adminFS:       http.FileServer(http.FS(sub)),
		logger:        newAccessLogger(store.LogFilePath()),
		shutdownToken: hex.EncodeToString(tokBytes),
	}
}

// ShutdownToken 返回当前实例的本地关闭校验令牌
func (m *Manager) ShutdownToken() string {
	return m.shutdownToken
}

// Start 启动主聚合服务并恢复历史启用的独立端口服务
func (m *Manager) Start() error {
	cfg := m.store.Snapshot()
	startPort := cfg.Settings.MainPort
	if startPort <= 0 {
		startPort = cfg.Settings.StartPort
	}
	mainPort := pathutil.FindAvailablePort(startPort, nil)

	m.mu.Lock()
	m.mainPort = mainPort
	m.mu.Unlock()

	now := time.Now().Unix()
	_ = m.store.Update(func(c *config.Config) error {
		c.Settings.MainPort = mainPort
		for i := range c.Routes {
			if c.Routes[i].Enabled {
				c.Routes[i].LastStartedAt = now
			}
		}
		return nil
	})

	handler := m.wrapCommon(m.buildMainHandler(), m.lookupMainFileSize)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", mainPort),
		Handler: handler,
	}

	m.mu.Lock()
	m.mainServer = srv
	m.mu.Unlock()

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// 主服务异常退出日志
			_ = err
		}
	}()

	m.syncDedicatedServers()
	_ = m.syncHTTPSServer()
	m.StartUpdateChecker()
	return nil
}

func (m *Manager) triggerQuitAsync() {
	if m.OnQuit == nil {
		return
	}
	go func() {
		time.Sleep(50 * time.Millisecond)
		m.OnQuit()
	}()
}

// MainPort 返回当前主服务工作端口
func (m *Manager) MainPort() int {
	m.mu.RLock()
	port := m.mainPort
	m.mu.RUnlock()
	return port
}

// AdminURL 返回本机管理界面完整地址
func (m *Manager) AdminURL() string {
	port := m.MainPort()
	cfg := m.store.Snapshot()
	return fmt.Sprintf("http://127.0.0.1:%d%s", port, cfg.Settings.AdminPath)
}

// Shutdown 优雅关闭所有 HTTP 服务
func (m *Manager) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	m.mu.Lock()
	mainSrv := m.mainServer
	httpsSrv := m.httpsServer
	acmeSrv := m.acmeHTTPServer
	m.httpsServer = nil
	m.acmeHTTPServer = nil
	m.httpsPort = 0
	deds := make([]*dedicatedEntry, 0, len(m.dedicated))
	for _, d := range m.dedicated {
		deds = append(deds, d)
	}
	m.dedicated = make(map[string]*dedicatedEntry)
	m.mu.Unlock()

	if mainSrv != nil {
		_ = mainSrv.Shutdown(ctx)
	}
	if httpsSrv != nil {
		_ = httpsSrv.Shutdown(ctx)
	}
	if acmeSrv != nil {
		_ = acmeSrv.Shutdown(ctx)
	}
	for _, d := range deds {
		_ = d.server.Shutdown(ctx)
	}
}

func (m *Manager) syncHTTPSServer() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	m.mu.Lock()
	oldHTTPS := m.httpsServer
	oldACME := m.acmeHTTPServer
	m.httpsServer = nil
	m.acmeHTTPServer = nil
	m.httpsPort = 0
	m.selfCertPath = ""
	used := map[int]bool{m.mainPort: true}
	for _, d := range m.dedicated {
		used[d.port] = true
	}
	m.mu.Unlock()

	if oldHTTPS != nil {
		_ = oldHTTPS.Shutdown(ctx)
	}
	if oldACME != nil {
		_ = oldACME.Shutdown(ctx)
	}

	cfg := m.store.Snapshot()
	if cfg.Settings.HTTPSMode == config.HTTPSModeOff {
		return nil
	}

	dataDir := filepath.Dir(m.store.FilePath())
	tlsCfg, acmeSrv, selfCert, err := buildTLSConfig(cfg.Settings, dataDir)
	if err != nil {
		return err
	}

	desired := cfg.Settings.HTTPSPort
	if desired <= 0 {
		desired = 3443
	}
	port := pathutil.FindAvailablePort(desired, used)
	ln, lnErr := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if lnErr != nil {
		if acmeSrv != nil {
			_ = acmeSrv.Close()
		}
		return lnErr
	}

	srv := &http.Server{
		Addr:      fmt.Sprintf(":%d", port),
		Handler:   m.wrapCommon(m.buildMainHandler(), m.lookupMainFileSize),
		TLSConfig: tlsCfg,
	}

	m.mu.Lock()
	m.httpsServer = srv
	m.httpsPort = port
	m.acmeHTTPServer = acmeSrv
	m.selfCertPath = selfCert
	m.mu.Unlock()

	go func() {
		if err := srv.ServeTLS(ln, "", ""); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = err
		}
	}()
	return nil
}

func (m *Manager) wrapCommon(next http.Handler, sizeLookup func(*http.Request) int64) http.Handler {
	corsEnabled := func() bool {
		return m.store.Snapshot().Settings.EnableCORS
	}
	cacheMode := func() string {
		return m.store.Snapshot().Settings.CacheMode
	}
	sabEnabled := func() bool {
		return m.store.Snapshot().Settings.EnableSAB
	}
	headerRules := func() []config.HeaderRule {
		return m.store.Snapshot().Settings.CustomHeaders
	}
	logEnabled := func() bool {
		return m.store.Snapshot().Settings.EnableAccessLog
	}
	limitKBLookup := func() int {
		return m.store.Snapshot().Settings.RateLimitKB
	}
	isAdmin := func(r *http.Request) bool {
		ap := m.store.Snapshot().Settings.AdminPath
		return strings.HasPrefix(r.URL.Path, ap) || r.URL.Path == "/_hfs_favicon*.svg" || r.URL.Path == "/_hfs_qrcode*.js"
	}
	return withAccessLog(m.logger, logEnabled,
		withRateLimit(limitKBLookup, isAdmin,
			withCustomHeaders(headerRules, isAdmin,
				withSecurityAndSAB(sabEnabled,
					withCacheControl(cacheMode, isAdmin,
						withCORS(corsEnabled, withGzip(next, sizeLookup)))))))
}

func (m *Manager) lookupMainFileSize(r *http.Request) int64 {
	cfg := m.store.Snapshot()
	reqPath := r.URL.Path
	for _, rt := range cfg.Routes {
		if !rt.Enabled || rt.Mode != config.RouteModeShared {
			continue
		}
		prefix := "/" + strings.Trim(rt.Prefix, "/") + "/"
		if strings.HasPrefix(reqPath, prefix) {
			rel := strings.TrimPrefix(reqPath, prefix)
			if target, err := safeJoinAndCheck(rt.Path, rel); err == nil {
				if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
					return fi.Size()
				}
			}
		}
	}
	return 0
}

func (m *Manager) buildMainHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_hfs_favicon*.svg" {
			serveFavicon(w, r)
			return
		}
		if r.URL.Path == "/_hfs_qrcode*.js" {
			serveQRCodeJS(w, r)
			return
		}

		cfg := m.store.Snapshot()
		adminPath := cfg.Settings.AdminPath
		adminNoSlash := strings.TrimSuffix(adminPath, "/")

		if r.URL.Path == adminNoSlash {
			if !cfg.Settings.AdminAllowRemote && !isLocalRequest(r) {
				http.NotFound(w, r)
				return
			}
			http.Redirect(w, r, adminPath, http.StatusFound)
			return
		}

		if strings.HasPrefix(r.URL.Path, adminPath) {
			if !cfg.Settings.AdminAllowRemote && !isLocalRequest(r) {
				http.NotFound(w, r)
				return
			}
			m.handleAdmin(w, r, adminPath)
			return
		}

		// 静态文件服务 IP 访问控制
		if cfg.Settings.FileIPMode != config.IPModeAll && !isLocalRequest(r) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		for _, rt := range cfg.Routes {
			if !rt.Enabled || rt.Mode != config.RouteModeShared {
				continue
			}
			prefixNoSlash := "/" + strings.Trim(rt.Prefix, "/")
			prefix := prefixNoSlash + "/"
			if r.URL.Path == prefixNoSlash {
				http.Redirect(w, r, prefix, http.StatusMovedPermanently)
				return
			}
			if strings.HasPrefix(r.URL.Path, prefix) {
				serveDirectoryOrFile(w, r, rt.Path, prefix, r.URL.Path, cfg.Settings.CustomMIMEs, rt.DisableIndex, !rt.HideDotfiles, !rt.DisableUpload, !rt.DisableDelete, !rt.DisableRename, m.UpdateInfo())
				return
			}
		}

		if r.URL.Path == "/" {
			serveNotFoundWithRoutes(w, r, cfg.Routes, m.MainPort())
			return
		}
		serveNotFound(w, r)
	})
}

func (m *Manager) syncDedicatedServers() {
	cfg := m.store.Snapshot()

	want := make(map[string]config.RouteItem)
	for _, rt := range cfg.Routes {
		if rt.Enabled && rt.Mode == config.RouteModeDedicated {
			want[rt.ID] = rt
		}
	}

	m.mu.Lock()
	// 关闭不再需要的独立端口服务
	for id, entry := range m.dedicated {
		rt, ok := want[id]
		if !ok || (rt.Port > 0 && rt.Port != entry.port && rt.ActualPort != entry.port) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = entry.server.Shutdown(ctx)
			cancel()
			delete(m.dedicated, id)
		}
	}

	usedPorts := map[int]bool{m.mainPort: true}
	for _, entry := range m.dedicated {
		usedPorts[entry.port] = true
	}

	// 启动新增的独立端口服务
	updatedActual := make(map[string]int)
	for id, rt := range want {
		if entry, exists := m.dedicated[id]; exists {
			updatedActual[id] = entry.port
			continue
		}
		desired := rt.Port
		if desired <= 0 {
			desired = cfg.Settings.StartPort + 1
		}
		port := pathutil.FindAvailablePort(desired, usedPorts)
		usedPorts[port] = true

		routeID := id
		routePath := rt.Path
		h := m.wrapCommon(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/_hfs_favicon*.svg" {
				serveFavicon(w, r)
				return
			}
			if r.URL.Path == "/_hfs_qrcode*.js" {
				serveQRCodeJS(w, r)
				return
			}
			curCfg := m.store.Snapshot()
			if curCfg.Settings.FileIPMode != config.IPModeAll && !isLocalRequest(r) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			disableIdx := false
			allowDotfiles := true
			allowUpload := true
			allowDelete := true
			allowRename := true
			for _, curRt := range curCfg.Routes {
				if curRt.ID == routeID {
					disableIdx = curRt.DisableIndex
					allowDotfiles = !curRt.HideDotfiles
					allowUpload = !curRt.DisableUpload
					allowDelete = !curRt.DisableDelete
					allowRename = !curRt.DisableRename
					break
				}
			}
			serveDirectoryOrFile(w, r, routePath, "/", r.URL.Path, curCfg.Settings.CustomMIMEs, disableIdx, allowDotfiles, allowUpload, allowDelete, allowRename, m.UpdateInfo())
		}), func(r *http.Request) int64 {
			if target, err := safeJoinAndCheck(routePath, r.URL.Path); err == nil {
				if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
					return fi.Size()
				}
			}
			return 0
		})

		srv := &http.Server{
			Addr:    fmt.Sprintf(":%d", port),
			Handler: h,
		}
		m.dedicated[id] = &dedicatedEntry{port: port, server: srv}
		updatedActual[id] = port

		go func(s *http.Server) {
			_ = s.ListenAndServe()
		}(srv)
	}
	m.mu.Unlock()

	if len(updatedActual) > 0 {
		_ = m.store.Update(func(c *config.Config) error {
			for i := range c.Routes {
				if p, ok := updatedActual[c.Routes[i].ID]; ok {
					c.Routes[i].ActualPort = p
				}
			}
			return nil
		})
	}
}

func (m *Manager) handleAdmin(w http.ResponseWriter, r *http.Request, adminPath string) {
	sub := strings.TrimPrefix(r.URL.Path, adminPath)
	if sub == "qrcode.js" {
		if b, err := web.FS.ReadFile("shared/qrcode.js"); err == nil {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = w.Write(b)
			return
		}
	}
	if strings.HasPrefix(sub, "api/") {
		m.handleAPI(w, r, strings.TrimPrefix(sub, "api/"))
		return
	}
	if sub == "" || sub == "index.html" {
		lang := ""
		if c, err := r.Cookie("hfs_admin_lang"); err == nil && strings.TrimSpace(c.Value) != "" {
			lang = i18n.Match(c.Value)
		} else if cfgLang := m.store.Snapshot().Settings.Language; cfgLang != "" {
			lang = i18n.Match(cfgLang)
		} else {
			lang = i18n.MatchAcceptLanguage(r.Header.Get("Accept-Language"))
		}
		var buf bytes.Buffer
		if err := adminTemplate.Execute(&buf, struct {
			Lang string
			T    map[string]string
		}{
			Lang: lang,
			T:    i18n.Bundle(lang),
		}); err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = buf.WriteTo(w)
			return
		}
	}
	http.StripPrefix(adminPath, m.adminFS).ServeHTTP(w, r)
}

func (m *Manager) handleAPI(w http.ResponseWriter, r *http.Request, endpoint string) {
	switch {
	case endpoint == "i18n" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"languages": i18n.Supported,
			"bundles":   i18n.AllBundles(),
		})

	case endpoint == "state" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, m.statePayload())

	case endpoint == "self-cert" && r.Method == http.MethodGet:
		m.mu.RLock()
		cp := m.selfCertPath
		m.mu.RUnlock()
		if cp == "" {
			writeErr(w, http.StatusNotFound, "self-signed certificate not active")
			return
		}
		w.Header().Set("Content-Disposition", `attachment; filename="hfs-mini.crt"`)
		http.ServeFile(w, r, cp)

	case endpoint == "reveal-app" && r.Method == http.MethodPost:
		if err := pathutil.RevealExecutable(); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})

	case endpoint == "pick-folder" && r.Method == http.MethodPost:
		if !isLocalRequest(r) {
			writeErr(w, http.StatusForbidden, "local request only")
			return
		}
		p, err := pathutil.PickFolder()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"path": p})

	case endpoint == "shutdown" && r.Method == http.MethodPost:
		if !isLocalRequest(r) || r.Header.Get("X-Shutdown-Token") != m.shutdownToken {
			writeErr(w, http.StatusForbidden, "forbidden")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		m.triggerQuitAsync()

	case endpoint == "quit" && r.Method == http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		m.triggerQuitAsync()

	case endpoint == "language" && r.Method == http.MethodPut:
		var body struct {
			Language string `json:"language"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		lang := i18n.Match(body.Language)
		_ = m.store.Update(func(c *config.Config) error {
			c.Settings.Language = lang
			return nil
		})
		if m.OnSettingsChanged != nil {
			m.OnSettingsChanged(m.store.Snapshot())
		}
		writeJSON(w, http.StatusOK, map[string]string{"language": lang})

	case endpoint == "headers" && r.Method == http.MethodPut:
		var body struct {
			CustomMIMEs   []config.MimeRule   `json:"custom_mimes"`
			CustomHeaders []config.HeaderRule `json:"custom_headers"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		_ = m.store.Update(func(c *config.Config) error {
			c.Settings.CustomMIMEs = body.CustomMIMEs
			c.Settings.CustomHeaders = body.CustomHeaders
			return nil
		})
		writeJSON(w, http.StatusOK, m.statePayload())

	case endpoint == "settings" && r.Method == http.MethodPut:
		var req config.Settings
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}

		curPort := m.MainPort()
		var newLn net.Listener
		var oldSrv *http.Server
		portChanged := req.StartPort > 0 && req.StartPort != curPort

		if portChanged {
			if req.StartPort < 1 || req.StartPort > 65535 {
				writeErr(w, http.StatusBadRequest, "invalid port")
				return
			}
			ln, err := net.Listen("tcp", fmt.Sprintf(":%d", req.StartPort))
			if err != nil {
				writeErr(w, http.StatusConflict, fmt.Sprintf("Port %d is already in use", req.StartPort))
				return
			}
			newLn = ln
		}

		err := m.store.Update(func(c *config.Config) error {
			if req.StartPort > 0 && req.StartPort <= 65535 {
				c.Settings.StartPort = req.StartPort
				if portChanged {
					c.Settings.MainPort = req.StartPort
				}
			}
			c.Settings.AdminPath = req.AdminPath
			c.Settings.AdminAllowRemote = req.AdminAllowRemote
			c.Settings.FileIPMode = req.FileIPMode
			c.Settings.AutoStart = req.AutoStart
			c.Settings.SilentStart = req.SilentStart
			c.Settings.AutoStartOnPaste = req.AutoStartOnPaste
			c.Settings.AutoOpenOnStart = req.AutoOpenOnStart
			c.Settings.EnableCORS = req.EnableCORS
			c.Settings.CacheMode = req.CacheMode
			c.Settings.EnableSAB = req.EnableSAB
			c.Settings.EnableAccessLog = req.EnableAccessLog
			c.Settings.DisableUpdateCheck = req.DisableUpdateCheck
			c.Settings.RateLimitKB = req.RateLimitKB
			c.Settings.HTTPSMode = req.HTTPSMode
			c.Settings.HTTPSPort = req.HTTPSPort
			c.Settings.TLSCertFile = req.TLSCertFile
			c.Settings.TLSKeyFile = req.TLSKeyFile
			c.Settings.ACMEDomain = req.ACMEDomain
			c.Settings.ACMEEmail = req.ACMEEmail
			return nil
		})
		if err != nil {
			if newLn != nil {
				_ = newLn.Close()
			}
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}

		if httpsErr := m.syncHTTPSServer(); httpsErr != nil {
			writeErr(w, http.StatusBadRequest, httpsErr.Error())
			return
		}

		if portChanged && newLn != nil {
			newSrv := &http.Server{
				Addr:    fmt.Sprintf(":%d", req.StartPort),
				Handler: m.wrapCommon(m.buildMainHandler(), m.lookupMainFileSize),
			}
			m.mu.Lock()
			oldSrv = m.mainServer
			m.mainServer = newSrv
			m.mainPort = req.StartPort
			m.mu.Unlock()

			go func() {
				if err := newSrv.Serve(newLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
					_ = err
				}
			}()
		}

		_ = autostart.SetEnabled(req.AutoStart, req.SilentStart)
		snap := m.store.Snapshot()
		if snap.Settings.DisableUpdateCheck {
			m.setUpdateInfo(UpdateInfo{})
		} else {
			go m.checkUpdateOnce()
		}
		if m.OnSettingsChanged != nil {
			m.OnSettingsChanged(snap)
		}
		writeJSON(w, http.StatusOK, m.statePayload())

		if oldSrv != nil {
			go func(s *http.Server) {
				time.Sleep(200 * time.Millisecond)
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = s.Shutdown(ctx)
			}(oldSrv)
		}

	case endpoint == "routes" && r.Method == http.MethodPost:
		m.apiAddRoute(w, r)

	case strings.HasPrefix(endpoint, "routes/"):
		rest := strings.TrimPrefix(endpoint, "routes/")
		if strings.HasSuffix(rest, "/toggle") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/toggle")
			m.apiToggleRoute(w, id)
			return
		}
		if strings.HasSuffix(rest, "/reveal") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/reveal")
			m.apiRevealRoute(w, id)
			return
		}
		if r.Method == http.MethodPut {
			m.apiUpdateRoute(w, r, rest)
			return
		}
		if r.Method == http.MethodDelete {
			m.apiDeleteRoute(w, rest)
			return
		}
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeErr(w, http.StatusNotFound, "not found")
	}
}

func (m *Manager) apiAddRoute(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RawPath       string `json:"raw_path"`
		Mode          string `json:"mode"`
		Port          int    `json:"port"`
		DisableIndex  bool   `json:"disable_index"`
		DisableUpload bool   `json:"disable_upload"`
		DisableDelete bool   `json:"disable_delete"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dir, fileName, isFile, err := pathutil.ResolvePath(body.RawPath)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Mode != config.RouteModeDedicated {
		body.Mode = config.RouteModeShared
	}

	snap := m.store.Snapshot()
	// 检查相同父级目录是否已存在，若存在则提示
	for _, rt := range snap.Routes {
		if strings.EqualFold(filepath.Clean(rt.Path), filepath.Clean(dir)) && rt.Mode == body.Mode {
			openURL := m.buildOpenURL(rt, fileName, isFile)
			writeJSON(w, http.StatusOK, map[string]any{
				"duplicate": true,
				"open_url":  openURL,
				"state":     m.statePayload(),
			})
			return
		}
	}

	existingPrefixes := make([]string, 0, len(snap.Routes))
	for _, rt := range snap.Routes {
		existingPrefixes = append(existingPrefixes, rt.Prefix)
	}
	prefix := pathutil.UniquePrefix(dir, existingPrefixes)

	now := time.Now().Unix()
	item := config.RouteItem{
		ID:            fmt.Sprintf("%d", time.Now().UnixNano()),
		Path:          dir,
		Prefix:        prefix,
		Mode:          body.Mode,
		Port:          body.Port,
		Enabled:       true,
		DisableIndex:  body.DisableIndex,
		DisableUpload: body.DisableUpload,
		DisableDelete: body.DisableDelete,
		DisableRename: body.DisableDelete,
		Source:        "manual",
		CreatedAt:     now,
		UpdatedAt:     now,
		LastStartedAt: now,
	}

	_ = m.store.Update(func(c *config.Config) error {
		c.Routes = append([]config.RouteItem{item}, c.Routes...)
		return nil
	})
	m.syncDedicatedServers()

	// 读取更新后的条目以获取独立端口 actual_port
	updated := m.store.Snapshot()
	for _, rt := range updated.Routes {
		if rt.ID == item.ID {
			item = rt
			break
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"duplicate": false,
		"open_url":  m.buildOpenURL(item, fileName, isFile),
		"state":     m.statePayload(),
	})
}

func (m *Manager) apiUpdateRoute(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Path          string `json:"path"`
		Prefix        string `json:"prefix"`
		Mode          string `json:"mode"`
		Port          int    `json:"port"`
		DisableIndex  *bool  `json:"disable_index"`
		HideDotfiles  *bool  `json:"hide_dotfiles"`
		DisableUpload *bool  `json:"disable_upload"`
		DisableDelete *bool  `json:"disable_delete"`
		DisableRename *bool  `json:"disable_rename"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dir, _, _, err := pathutil.ResolvePath(body.Path)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Mode != config.RouteModeDedicated {
		body.Mode = config.RouteModeShared
	}

	err = m.store.Update(func(c *config.Config) error {
		for i := range c.Routes {
			if c.Routes[i].ID == id {
				c.Routes[i].Path = dir
				if p := strings.Trim(body.Prefix, "/"); p != "" {
					c.Routes[i].Prefix = p
				}
				c.Routes[i].Mode = body.Mode
				c.Routes[i].Port = body.Port
				if body.DisableIndex != nil {
					c.Routes[i].DisableIndex = *body.DisableIndex
				}
				if body.HideDotfiles != nil {
					c.Routes[i].HideDotfiles = *body.HideDotfiles
				}
				if body.DisableUpload != nil {
					c.Routes[i].DisableUpload = *body.DisableUpload
				}
				if body.DisableDelete != nil {
					c.Routes[i].DisableDelete = *body.DisableDelete
				}
				if body.DisableRename != nil {
					c.Routes[i].DisableRename = *body.DisableRename
				}
				c.Routes[i].UpdatedAt = time.Now().Unix()
				return nil
			}
		}
		return fmt.Errorf("route not found")
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	m.syncDedicatedServers()
	writeJSON(w, http.StatusOK, m.statePayload())
}

func (m *Manager) apiToggleRoute(w http.ResponseWriter, id string) {
	now := time.Now().Unix()
	err := m.store.Update(func(c *config.Config) error {
		for i := range c.Routes {
			if c.Routes[i].ID == id {
				c.Routes[i].Enabled = !c.Routes[i].Enabled
				c.Routes[i].UpdatedAt = now
				if c.Routes[i].Enabled {
					c.Routes[i].LastStartedAt = now
				}
				return nil
			}
		}
		return fmt.Errorf("route not found")
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	m.syncDedicatedServers()
	writeJSON(w, http.StatusOK, m.statePayload())
}

func (m *Manager) apiDeleteRoute(w http.ResponseWriter, id string) {
	_ = m.store.Update(func(c *config.Config) error {
		out := make([]config.RouteItem, 0, len(c.Routes))
		for _, rt := range c.Routes {
			if rt.ID != id {
				out = append(out, rt)
			}
		}
		c.Routes = out
		return nil
	})
	m.syncDedicatedServers()
	writeJSON(w, http.StatusOK, m.statePayload())
}

func (m *Manager) apiRevealRoute(w http.ResponseWriter, id string) {
	snap := m.store.Snapshot()
	for _, rt := range snap.Routes {
		if rt.ID == id {
			if err := pathutil.RevealPath(rt.Path); err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
			return
		}
	}
	writeErr(w, http.StatusNotFound, "route not found")
}

// FirstEnabledRouteURL 返回首个已启用挂载目录的本地访问地址
func (m *Manager) FirstEnabledRouteURL() string {
	snap := m.store.Snapshot()
	for _, rt := range snap.Routes {
		if rt.Enabled {
			return m.buildOpenURL(rt, "", false)
		}
	}
	return ""
}

// RouteURLByPath 根据本地目录路径返回已启用挂载项的访问地址
func (m *Manager) RouteURLByPath(dir string) string {
	if dir == "" {
		return ""
	}
	cleanDir := filepath.Clean(dir)
	snap := m.store.Snapshot()
	for _, rt := range snap.Routes {
		if rt.Enabled && strings.EqualFold(filepath.Clean(rt.Path), cleanDir) {
			return m.buildOpenURL(rt, "", false)
		}
	}
	return ""
}

func (m *Manager) buildOpenURL(rt config.RouteItem, fileName string, isFile bool) string {
	m.mu.RLock()
	mainPort := m.mainPort
	m.mu.RUnlock()

	var base string
	if rt.Mode == config.RouteModeDedicated {
		port := rt.ActualPort
		if port <= 0 {
			port = rt.Port
		}
		if port <= 0 {
			port = mainPort
		}
		base = fmt.Sprintf("http://127.0.0.1:%d/", port)
	} else {
		base = fmt.Sprintf("http://127.0.0.1:%d/%s/", mainPort, url.PathEscape(rt.Prefix))
	}
	if isFile && fileName != "" {
		return base + url.PathEscape(fileName)
	}
	return base
}

func (m *Manager) statePayload() map[string]any {
	m.mu.RLock()
	mp := m.mainPort
	hp := m.httpsPort
	m.mu.RUnlock()
	snap := m.store.Snapshot()
	return map[string]any{
		"version":    version.Version,
		"homepage":   version.Homepage,
		"main_port":  mp,
		"https_port": hp,
		"ips":        pathutil.GetLocalIPs(),
		"settings":    snap.Settings,
		"routes":      snap.Routes,
		"update_info": m.UpdateInfo(),
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
