package tray

import (
	_ "embed"
	"fmt"
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"

	"hfs-mini/internal/autostart"
	"hfs-mini/internal/config"
	"hfs-mini/internal/i18n"
	"hfs-mini/internal/pathutil"
	"hfs-mini/internal/server"
	"hfs-mini/internal/version"
)

//go:embed icon.ico
var trayIconICO []byte

//go:embed icon.png
var trayIconPNG []byte

type langMenuItem struct {
	code string
	item *systray.MenuItem
}

// Controller 管理托盘菜单及状态同步
type Controller struct {
	store        *config.Store
	mgr          *server.Manager
	mTitle       *systray.MenuItem
	mGithub      *systray.MenuItem
	mOpen        *systray.MenuItem
	mCopy        *systray.MenuItem
	mRevealApp   *systray.MenuItem
	mAutoStart   *systray.MenuItem
	mLang        *systray.MenuItem
	mQuit        *systray.MenuItem
	langItems    []langMenuItem
	openOnReady  bool
	extraOpenURL string
	urlMu        sync.RWMutex
	githubURL    string
	hasUpdate    bool
}

// Run 启动系统托盘主循环（阻塞直到退出）
func Run(store *config.Store, mgr *server.Manager, openOnReady bool, extraOpenURL string) {
	c := &Controller{
		store:        store,
		mgr:          mgr,
		openOnReady:  openOnReady,
		extraOpenURL: extraOpenURL,
		githubURL:    "https://github.com/ok365/hfs-mini",
	}
	mgr.OnSettingsChanged = func(cfg config.Config) {
		c.SyncAutoStart(cfg.Settings.AutoStart)
		lang := cfg.Settings.Language
		if lang == "" {
			lang = i18n.DetectSystemLang()
		}
		c.ApplyLanguage(lang)
	}
	mgr.OnUpdateAvailable = func(info server.UpdateInfo) {
		c.ApplyUpdateInfo(info)
	}
	systray.Run(c.onReady, c.onExit)
}

// ApplyUpdateInfo 更新托盘第 2 项的标题与跳转地址
func (c *Controller) ApplyUpdateInfo(info server.UpdateInfo) {
	c.urlMu.Lock()
	c.hasUpdate = info.HasUpdate
	if info.HasUpdate && info.ReleaseURL != "" {
		c.githubURL = info.ReleaseURL
	} else {
		c.githubURL = "https://github.com/ok365/hfs-mini"
	}
	c.urlMu.Unlock()

	c.updateGithubMenuTitle(c.store.Snapshot().Settings.Language)
}

func (c *Controller) updateGithubMenuTitle(langCode string) {
	if c.mGithub == nil {
		return
	}
	c.urlMu.RLock()
	hasUpd := c.hasUpdate
	c.urlMu.RUnlock()
	if hasUpd {
		bundle := i18n.Bundle(langCode)
		label := bundle["new_version_available"]
		if label == "" {
			label = "New Version"
		}
		c.mGithub.SetTitle(fmt.Sprintf("HFS mini (%s!)", label))
	} else {
		c.mGithub.SetTitle("HFS mini GitHub")
	}
}

func (c *Controller) getGithubURL() string {
	c.urlMu.RLock()
	defer c.urlMu.RUnlock()
	if c.githubURL != "" {
		return c.githubURL
	}
	return "https://github.com/ok365/hfs-mini"
}

// SyncAutoStart 同步托盘菜单上的开机启动勾选状态
func (c *Controller) SyncAutoStart(enabled bool) {
	if c.mAutoStart == nil {
		return
	}
	if enabled {
		c.mAutoStart.Check()
	} else {
		c.mAutoStart.Uncheck()
	}
}

// ApplyLanguage 实时更新托盘所有菜单文字与语言勾选状态（无需重启）
func (c *Controller) ApplyLanguage(langCode string) {
	if c.mOpen == nil {
		return
	}
	code := i18n.Match(langCode)
	bundle := i18n.Bundle(code)
	t := func(key string) string {
		if v, ok := bundle[key]; ok && v != "" {
			return v
		}
		return key
	}

	brand := "HFS Mini"
	switch code {
	case "zh-CN":
		brand = "HFS Mini 服务器"
	case "en":
		brand = "HFS Mini Server"
	}
	if c.mTitle != nil {
		c.mTitle.SetTitle(fmt.Sprintf("%s v%s", brand, version.Version))
	}

	c.mOpen.SetTitle(t("tray_open"))
	c.mCopy.SetTitle(t("tray_copy"))
	if c.mRevealApp != nil {
		c.mRevealApp.SetTitle(t("btn_open_app_dir"))
	}
	c.mAutoStart.SetTitle(t("tray_autostart"))
	if label := t("lang_label"); label != "" && label != "Language" {
		c.mLang.SetTitle("Language (" + label + ")")
	} else {
		c.mLang.SetTitle("Language")
	}
	c.mQuit.SetTitle(t("tray_quit"))
	c.updateGithubMenuTitle(code)
	systray.SetTooltip(fmt.Sprintf("%s v%s, %s: %d", brand, version.Version, t("tray_port"), c.mgr.MainPort()))

	for _, li := range c.langItems {
		if li.code == code {
			li.item.Check()
		} else {
			li.item.Uncheck()
		}
	}
}

func (c *Controller) onReady() {
	if runtime.GOOS == "windows" {
		systray.SetIcon(trayIconICO)
	} else {
		systray.SetIcon(trayIconPNG)
	}
	systray.SetTooltip("hfs-mini")

	// 左键点击托盘图标打开管理界面
	systray.SetOnTapped(func() {
		_ = pathutil.OpenBrowser(c.mgr.AdminURL())
	})

	cfg := c.store.Snapshot()
	activeLang := cfg.Settings.Language
	if activeLang == "" {
		activeLang = i18n.DetectSystemLang()
	} else {
		activeLang = i18n.Match(activeLang)
	}

	c.mTitle = systray.AddMenuItem("HFS Mini", "")
	c.mGithub = systray.AddMenuItem("HFS mini GitHub", "")
	systray.AddSeparator()

	c.mOpen = systray.AddMenuItem("Open", "")
	c.mCopy = systray.AddMenuItem("Copy URL", "")
	c.mRevealApp = systray.AddMenuItem("Open Program Folder", "")
	c.mAutoStart = systray.AddMenuItemCheckbox("Launch at Startup", "", cfg.Settings.AutoStart)
	c.mLang = systray.AddMenuItem("Language", "")

	c.langItems = make([]langMenuItem, 0, len(i18n.Supported))
	for _, meta := range i18n.Supported {
		sub := c.mLang.AddSubMenuItemCheckbox(meta.Name, meta.Code, meta.Code == activeLang)
		c.langItems = append(c.langItems, langMenuItem{code: meta.Code, item: sub})
	}

	c.mQuit = systray.AddMenuItem("Quit", "")
	c.ApplyLanguage(activeLang)
	c.ApplyUpdateInfo(c.mgr.UpdateInfo())

	if c.openOnReady {
		_ = pathutil.OpenBrowser(c.mgr.AdminURL())
		if c.extraOpenURL != "" {
			extra := c.extraOpenURL
			go func() {
				time.Sleep(250 * time.Millisecond)
				_ = pathutil.OpenBrowser(extra)
			}()
		}
	}

	// 为每个语言子菜单启动监听转发到统一 channel
	langClickCh := make(chan string, 4)
	for _, li := range c.langItems {
		code := li.code
		item := li.item
		go func() {
			for range item.ClickedCh {
				langClickCh <- code
			}
		}()
	}

	go func() {
		for {
			select {
			case <-c.mTitle.ClickedCh:
				_ = pathutil.OpenBrowser(version.Homepage)
			case <-c.mGithub.ClickedCh:
				_ = pathutil.OpenBrowser(c.getGithubURL())
			case <-c.mOpen.ClickedCh:
				_ = pathutil.OpenBrowser(c.mgr.AdminURL())
			case <-c.mCopy.ClickedCh:
				_ = pathutil.CopyToClipboard(c.mgr.AdminURL())
			case <-c.mRevealApp.ClickedCh:
				_ = pathutil.RevealExecutable()
			case <-c.mAutoStart.ClickedCh:
				next := !c.mAutoStart.Checked()
				c.SyncAutoStart(next)
				snap := c.store.Snapshot()
				_ = c.store.Update(func(cfg *config.Config) error {
					cfg.Settings.AutoStart = next
					return nil
				})
				_ = autostart.SetEnabled(next, snap.Settings.SilentStart)
			case code := <-langClickCh:
				c.ApplyLanguage(code)
				_ = c.store.Update(func(cfg *config.Config) error {
					cfg.Settings.Language = code
					return nil
				})
			case <-c.mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

var quitOnce sync.Once

// Quit 幂等退出系统托盘主循环（供信号处理或 CLI stop 调用）
func Quit() {
	quitOnce.Do(func() {
		systray.Quit()
	})
}

func (c *Controller) onExit() {
	c.mgr.Shutdown()
}
