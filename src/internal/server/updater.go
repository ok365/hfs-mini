package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hfs-mini/internal/version"
)

const (
	githubLatestReleaseAPI = "https://api.github.com/repos/ok365/hfs-mini/releases/latest"
	githubReleasesPage     = "https://github.com/ok365/hfs-mini/releases"
	updateCheckInterval    = 24 * time.Hour
)

// UpdateInfo 描述最新版本检测结果
type UpdateInfo struct {
	HasUpdate     bool   `json:"has_update"`
	LatestVersion string `json:"latest_version"`
	ReleaseURL    string `json:"release_url"`
}

// UpdateInfo 返回当前缓存的版本检测结果
func (m *Manager) UpdateInfo() UpdateInfo {
	m.updateMu.RLock()
	defer m.updateMu.RUnlock()
	return m.updateInfo
}

// StartUpdateChecker 启动后台版本检查任务：启动后立即静默检查一次，之后每 24 小时检查一次
func (m *Manager) StartUpdateChecker() {
	go func() {
		m.checkUpdateOnce()
		ticker := time.NewTicker(updateCheckInterval)
		defer ticker.Stop()
		for range ticker.C {
			m.checkUpdateOnce()
		}
	}()
}

func (m *Manager) setUpdateInfo(info UpdateInfo) {
	m.updateMu.Lock()
	m.updateInfo = info
	m.updateMu.Unlock()
	if m.OnUpdateAvailable != nil {
		m.OnUpdateAvailable(info)
	}
}

func (m *Manager) checkUpdateOnce() {
	if m.store.Snapshot().Settings.DisableUpdateCheck {
		m.setUpdateInfo(UpdateInfo{})
		return
	}

	req, err := http.NewRequest(http.MethodGet, githubLatestReleaseAPI, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "HFS-Mini/"+version.Version)
	req.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}

	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return
	}

	latest := normalizeVersionTag(rel.TagName)
	if latest == "" || !isNewerVersion(latest, version.Version) {
		m.setUpdateInfo(UpdateInfo{})
		return
	}

	releaseURL := strings.TrimSpace(rel.HTMLURL)
	if releaseURL == "" {
		releaseURL = githubReleasesPage
	}
	m.setUpdateInfo(UpdateInfo{
		HasUpdate:     true,
		LatestVersion: latest,
		ReleaseURL:    releaseURL,
	})
}

func normalizeVersionTag(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if idx := strings.IndexAny(s, "-+"); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func parseSemverParts(v string) [3]int {
	var out [3]int
	parts := strings.Split(normalizeVersionTag(v), ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

func isNewerVersion(latest, current string) bool {
	a := parseSemverParts(latest)
	b := parseSemverParts(current)
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
