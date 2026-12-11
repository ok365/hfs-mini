package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"hfs-mini/internal/config"
	"hfs-mini/internal/i18n"
	"hfs-mini/internal/pathutil"
	"hfs-mini/internal/version"
	"hfs-mini/web"
)

const htmlInitialLimit = 200

var (
	dirTemplate = template.Must(template.ParseFS(web.FS, "templates/dir_list.html"))
	dirBufPool  = sync.Pool{
		New: func() any {
			return new(bytes.Buffer)
		},
	}
)

type breadcrumbItem struct {
	Name string
	Href string
}

type dirEntryView struct {
	Name      string
	Href      string
	IsDir     bool
	Size      int64
	HumanSize string
	MTime     int64
	HumanTime string
}

type dirTemplateData struct {
	Title          string
	DefaultLang    string
	T              map[string]string
	Version        string
	Homepage       string
	MountPrefix    string
	Breadcrumbs    []breadcrumbItem
	LocalIPs       []string
	AllowUpload    bool
	AllowDelete    bool
	AllowRename    bool
	HasUpdate      bool
	LatestVersion  string
	ReleaseURL     string
	InitialItems   []dirEntryView
	ExtraItemsJSON template.JS
	LocalesJSON    template.JS
	LangsJSON      template.JS
}

// safeJoinAndCheck 防路径穿越与越权软链接校验
func safeJoinAndCheck(rootDir string, reqRelPath string) (string, error) {
	rootAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return "", err
	}
	rootReal, err := filepath.EvalSymlinks(rootAbs)
	if err != nil {
		rootReal = rootAbs
	}

	cleaned := path.Clean("/" + reqRelPath)
	relOS := filepath.FromSlash(strings.TrimPrefix(cleaned, "/"))
	target := filepath.Join(rootAbs, relOS)

	rel, err := filepath.Rel(rootAbs, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path traversal denied")
	}

	targetReal, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", err
	}
	relReal, err := filepath.Rel(rootReal, targetReal)
	if err != nil || relReal == ".." || strings.HasPrefix(relReal, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("symlink escape denied")
	}
	return targetReal, nil
}

func hasDotSegment(relPath string) bool {
	cleaned := strings.Trim(path.Clean("/"+relPath), "/")
	if cleaned == "" {
		return false
	}
	for _, seg := range strings.Split(cleaned, "/") {
		if strings.HasPrefix(seg, ".") {
			return true
		}
	}
	return false
}

func resolveRequestLang(r *http.Request, cookieName string) string {
	if c, err := r.Cookie(cookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return i18n.Match(c.Value)
	}
	return i18n.MatchAcceptLanguage(r.Header.Get("Accept-Language"))
}

func serveFileDirect(w http.ResponseWriter, r *http.Request, filePath string, info os.FileInfo) {
	f, err := os.Open(filePath)
	if err != nil {
		serveNotFound(w, r)
		return
	}
	defer f.Close()
	http.ServeContent(w, r, info.Name(), info.ModTime(), f)
}

// serveDirectoryOrFile 处理静态目录列表渲染与文件下载（原生支持 Range）
func serveDirectoryOrFile(w http.ResponseWriter, r *http.Request, rootDir string, mountPrefix string, fullReqPath string, customMIMEs []config.MimeRule, disableIndex bool, allowDotfiles bool, allowUpload bool, allowDelete bool, allowRename bool, upd UpdateInfo) {
	relPath := strings.TrimPrefix(fullReqPath, mountPrefix)
	if !allowDotfiles && hasDotSegment(relPath) {
		serveNotFound(w, r)
		return
	}
	target, err := safeJoinAndCheck(rootDir, relPath)
	if err != nil {
		serveNotFound(w, r)
		return
	}

	info, err := os.Stat(target)
	if err != nil {
		serveNotFound(w, r)
		return
	}

	if !info.IsDir() {
		if r.URL.Query().Get("HFSminiDownload") == "1" {
			base := filepath.Base(target)
			safeName := strings.ReplaceAll(base, `"`, `\"`)
			encodedName := url.PathEscape(base)
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, safeName, encodedName))
		} else if ct := resolveContentType(target, customMIMEs); ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		serveFileDirect(w, r, target, info)
		return
	}

	// 目录请求确保以 / 结尾，避免相对链接错位
	if !strings.HasSuffix(r.URL.Path, "/") {
		http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
		return
	}

	if r.URL.Query().Get("HFSminiZip") == "1" {
		serveStreamZip(w, r, rootDir, relPath, target, allowDotfiles)
		return
	}
	if r.URL.Query().Get("HFSminiUpload") == "1" {
		serveChunkUpload(w, r, target, allowUpload)
		return
	}
	if r.URL.Query().Get("HFSminiDelete") == "1" {
		serveDeleteEntry(w, r, rootDir, relPath, allowDelete)
		return
	}
	if r.URL.Query().Get("HFSminiRename") == "1" {
		serveRenameEntry(w, r, rootDir, relPath, allowRename)
		return
	}

	if !disableIndex && r.URL.Query().Get("HFSminiView") != "list" {
		indexFile := filepath.Join(target, "index.html")
		if idxInfo, idxErr := os.Stat(indexFile); idxErr == nil && !idxInfo.IsDir() {
			serveFileDirect(w, r, indexFile, idxInfo)
			return
		}
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	items := make([]dirEntryView, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".hfsmini_part_") {
			continue
		}
		if !allowDotfiles && strings.HasPrefix(name, ".") {
			continue
		}
		fi, fiErr := entry.Info()
		if fiErr != nil {
			continue
		}
		isDir := entry.IsDir()
		href := url.PathEscape(name)
		if isDir {
			href += "/"
		}
		items = append(items, dirEntryView{
			Name:      name,
			Href:      href,
			IsDir:     isDir,
			Size:      fi.Size(),
			HumanSize: humanFileSize(fi.Size()),
			MTime:     fi.ModTime().Unix(),
			HumanTime: fi.ModTime().Format("2006-01-02 15:04:05"),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir != items[j].IsDir {
			return items[i].IsDir
		}
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	initial := items
	extra := [][]any{}
	if len(items) > htmlInitialLimit {
		initial = items[:htmlInitialLimit]
		for _, it := range items[htmlInitialLimit:] {
			dirFlag := 0
			if it.IsDir {
				dirFlag = 1
			}
			extra = append(extra, []any{it.Name, dirFlag, it.Size, it.MTime})
		}
	}

	lang := resolveRequestLang(r, "hfs_dir_lang")
	extraBytes, _ := json.Marshal(extra)
	localesBytes, _ := json.Marshal(map[string]map[string]string{lang: i18n.Bundle(lang)})
	langsBytes, _ := json.Marshal(i18n.Supported)

	dirTitle := filepath.Base(filepath.Clean(target))
	if dirTitle == "" || dirTitle == "." || dirTitle == string(filepath.Separator) {
		dirTitle = fullReqPath
	}
	data := dirTemplateData{
		Title:          dirTitle,
		DefaultLang:    lang,
		T:              i18n.Bundle(lang),
		Version:        version.Version,
		Homepage:       version.Homepage,
		MountPrefix:    mountPrefix,
		Breadcrumbs:    buildBreadcrumbs(fullReqPath),
		LocalIPs:       pathutil.GetLocalIPs(),
		AllowUpload:    allowUpload,
		AllowDelete:    allowDelete,
		AllowRename:    allowRename,
		HasUpdate:      upd.HasUpdate,
		LatestVersion:  upd.LatestVersion,
		ReleaseURL:     upd.ReleaseURL,
		InitialItems:   initial,
		ExtraItemsJSON: template.JS(extraBytes),
		LocalesJSON:    template.JS(localesBytes),
		LangsJSON:      template.JS(langsBytes),
	}

	buf := dirBufPool.Get().(*bytes.Buffer)
	buf.Reset()
	if err := dirTemplate.Execute(buf, data); err != nil {
		dirBufPool.Put(buf)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
	if buf.Cap() <= 4*1024*1024 {
		dirBufPool.Put(buf)
	}
}

func buildBreadcrumbs(fullPath string) []breadcrumbItem {
	trimmed := strings.Trim(fullPath, "/")
	if trimmed == "" {
		return nil
	}
	parts := strings.Split(trimmed, "/")
	crumbs := make([]breadcrumbItem, 0, len(parts))
	acc := ""
	for _, p := range parts {
		acc += "/" + url.PathEscape(p)
		crumbs = append(crumbs, breadcrumbItem{
			Name: p,
			Href: acc + "/",
		})
	}
	return crumbs
}

func humanFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	val := float64(bytes) / 1024
	u := 0
	for val >= 1024 && u < len(units)-1 {
		val /= 1024
		u++
	}
	return fmt.Sprintf("%.2f %s", val, units[u])
}

// serveNotFound 输出简洁的 404 HTML 页面，底部展示开源仓库与官网链接
func serveNotFound(w http.ResponseWriter, r *http.Request) {
	serveNotFoundWithRoutes(w, r, nil, 0)
}

// serveNotFoundWithRoutes 输出 404 HTML 页面；当 routes 非空时在卡片内展示当前已启用的共享文件夹入口
func serveNotFoundWithRoutes(w http.ResponseWriter, r *http.Request, routes []config.RouteItem, mainPort int) {
	lang := "en"
	if r != nil {
		lang = resolveRequestLang(r, "hfs_dir_lang")
	}
	title := "404 - Page Not Found"
	desc := "The requested file or directory could not be found."
	routesTitle := "Shared Folders"
	routesEmpty := "No shared folders enabled."
	ghLabel := "GitHub Open Source"
	siteLabel := "HFS mini Website"
	switch lang {
	case "zh-CN":
		title = "404 - 页面未找到"
		desc = "请求的文件或目录不存在。"
		routesTitle = "当前共享的文件夹"
		routesEmpty = "暂无已启用的共享文件夹。"
		ghLabel = "GitHub 开源项目"
		siteLabel = "HFS mini 网站"
	case "zh-TW":
		title = "404 - 找不到頁面"
		desc = "請求的檔案或目錄不存在。"
		routesTitle = "目前共用的資料夾"
		routesEmpty = "暫無已啟用的共用資料夾。"
		ghLabel = "GitHub 開源專案"
		siteLabel = "HFS mini 網站"
	}

	routesHTML := ""
	if routes != nil {
		scheme := "http"
		host := "127.0.0.1"
		if r != nil {
			if r.TLS != nil {
				scheme = "https"
			}
			if h, _, err := net.SplitHostPort(r.Host); err == nil && h != "" {
				host = h
			} else if r.Host != "" {
				host = r.Host
			}
		}
		var items strings.Builder
		for _, rt := range routes {
			if !rt.Enabled {
				continue
			}
			var href, label string
			if rt.Mode == config.RouteModeDedicated {
				p := rt.ActualPort
				if p <= 0 {
					p = rt.Port
				}
				if p <= 0 {
					p = mainPort
				}
				href = fmt.Sprintf("%s://%s:%d/", scheme, host, p)
				label = fmt.Sprintf("/ (:%d)", p)
			} else {
				prefix := "/" + strings.Trim(rt.Prefix, "/") + "/"
				href = prefix
				label = prefix
			}
			folderName := filepath.Base(filepath.Clean(rt.Path))
			items.WriteString(fmt.Sprintf(`<li><a href="%s">%s</a><span>%s</span></li>`,
				template.HTMLEscapeString(href),
				template.HTMLEscapeString(label),
				template.HTMLEscapeString(folderName)))
		}
		if items.Len() > 0 {
			routesHTML = fmt.Sprintf(`<div class="routes"><h2>%s</h2><ul>%s</ul></div>`,
				template.HTMLEscapeString(routesTitle), items.String())
		} else {
			routesHTML = fmt.Sprintf(`<div class="routes"><p class="routes-empty">%s</p></div>`,
				template.HTMLEscapeString(routesEmpty))
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="%s">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
<style>
  :root { color-scheme: light dark; --bg: #f6f8fa; --card: #fff; --text: #1f2328; --muted: #656d76; --border: #d0d7de; --accent: #0969da; --hover: #f3f4f6; }
  @media (prefers-color-scheme: dark) { :root { --bg: #0d1117; --card: #161b22; --text: #e6edf3; --muted: #8b949e; --border: #30363d; --accent: #58a6ff; --hover: #21262d; } }
  * { box-sizing: border-box; }
  body { margin: 0; min-height: 100vh; display: flex; flex-direction: column; justify-content: space-between; align-items: center; padding: 32px 16px; background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; }
  .box { margin: auto 0; max-width: 520px; width: 100%%; background: var(--card); border: 1px solid var(--border); border-radius: 12px; padding: 36px 28px; text-align: center; }
  .code { font-size: 56px; font-weight: 700; line-height: 1; letter-spacing: -0.02em; color: var(--accent); margin-bottom: 12px; }
  h1 { margin: 0 0 8px; font-size: 20px; font-weight: 600; }
  p { margin: 0; color: var(--muted); font-size: 14px; line-height: 1.6; }
  .routes { margin-top: 22px; padding-top: 18px; border-top: 1px solid var(--border); text-align: left; }
  .routes h2 { margin: 0 0 10px; font-size: 14px; font-weight: 600; color: var(--text); }
  .routes ul { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 6px; }
  .routes li { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 8px 10px; border: 1px solid var(--border); border-radius: 8px; font-size: 13px; }
  .routes li:hover { background: var(--hover); }
  .routes li a { color: var(--accent); font-weight: 600; text-decoration: none; word-break: break-all; }
  .routes li a:hover { text-decoration: underline; }
  .routes li span { color: var(--muted); font-size: 12px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; max-width: 55%%; }
  .routes-empty { text-align: center; font-size: 13px; color: var(--muted); }
  footer { display: flex; flex-direction: column; align-items: center; gap: 6px; font-size: 13px; color: var(--muted); padding-top: 16px; }
  footer a { color: var(--accent); text-decoration: none; }
  footer a:hover { text-decoration: underline; }
</style>
</head>
<body>
  <div class="box">
    <div class="code">404</div>
    <h1>%s</h1>
    <p>%s</p>
    %s
  </div>
  <footer>
    <a href="https://github.com/ok365/hfs-mini" target="_blank" rel="noopener">%s</a>
    <a href="%s" target="_blank" rel="noopener">%s</a>
  </footer>
</body>
</html>`, template.HTMLEscapeString(lang), template.HTMLEscapeString(title), template.HTMLEscapeString(title), template.HTMLEscapeString(desc), routesHTML, template.HTMLEscapeString(ghLabel), template.HTMLEscapeString(version.Homepage), template.HTMLEscapeString(siteLabel))
}

// serveFavicon 输出内嵌的主机 H 造型 SVG 作为网页 Favicon
func serveFavicon(w http.ResponseWriter, _ *http.Request) {
	svg, err := web.FS.ReadFile("assets/icon.svg")
	if err != nil {
		http.NotFound(w, nil)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	_, _ = w.Write(svg)
}

// serveQRCodeJS 输出可强缓存的独立 qrcode.js，避免内联到每个目录页 HTML
func serveQRCodeJS(w http.ResponseWriter, _ *http.Request) {
	b, err := web.FS.ReadFile("shared/qrcode.js")
	if err != nil {
		http.NotFound(w, nil)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(b)
}

// serveStreamZip 流式打包多选文件或目录为 ZIP（边读边压缩直出，零磁盘临时文件）
func serveStreamZip(w http.ResponseWriter, r *http.Request, rootDir, baseRelPath, dirTarget string, allowDotfiles bool) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	items := r.Form["items"]
	if len(items) == 0 {
		http.Error(w, "no items selected", http.StatusBadRequest)
		return
	}

	zipName := filepath.Base(dirTarget)
	if zipName == "" || zipName == "." || zipName == string(filepath.Separator) {
		zipName = "archive"
	}
	zipName += ".zip"

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`,
		strings.ReplaceAll(zipName, `"`, `\"`), url.PathEscape(zipName)))

	zw := zip.NewWriter(w)
	defer zw.Close()

	for _, name := range items {
		cleanName := filepath.Base(strings.TrimSpace(name))
		if cleanName == "" || cleanName == "." || cleanName == ".." {
			continue
		}
		if !allowDotfiles && strings.HasPrefix(cleanName, ".") {
			continue
		}
		itemRel := path.Join(baseRelPath, cleanName)
		fullTarget, err := safeJoinAndCheck(rootDir, itemRel)
		if err != nil {
			continue
		}
		fi, err := os.Stat(fullTarget)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			_ = addFileToZip(zw, fullTarget, cleanName, fi)
			continue
		}
		_ = filepath.WalkDir(fullTarget, func(walkPath string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if !allowDotfiles && walkPath != fullTarget && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			relFromItem, err := filepath.Rel(fullTarget, walkPath)
			if err != nil {
				return nil
			}
			zipPath := filepath.ToSlash(filepath.Join(cleanName, relFromItem))
			if d.IsDir() {
				if zipPath != "" {
					_, _ = zw.Create(strings.TrimSuffix(zipPath, "/") + "/")
				}
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			return addFileToZip(zw, walkPath, zipPath, info)
		})
	}
}

func addFileToZip(zw *zip.Writer, filePath, zipEntryPath string, fi os.FileInfo) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	hdr, err := zip.FileInfoHeader(fi)
	if err != nil {
		return err
	}
	hdr.Name = filepath.ToSlash(zipEntryPath)
	hdr.Method = zip.Deflate

	writer, err := zw.CreateHeader(hdr)
	if err != nil {
		return err
	}
	_, err = io.Copy(writer, f)
	return err
}

func sanitizeUploadID(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
			if b.Len() >= 48 {
				break
			}
		}
	}
	if b.Len() == 0 {
		return "0"
	}
	return b.String()
}

func uniqueUploadTarget(dirTarget, name string) (string, string) {
	candidate := filepath.Join(dirTarget, name)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return name, candidate
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 1; i < 10000; i++ {
		alt := fmt.Sprintf("%s (%d)%s", stem, i, ext)
		p := filepath.Join(dirTarget, alt)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return alt, p
		}
	}
	alt := fmt.Sprintf("%s (%d)%s", stem, os.Getpid(), ext)
	return alt, filepath.Join(dirTarget, alt)
}

func serveChunkUpload(w http.ResponseWriter, r *http.Request, dirTarget string, allowUpload bool) {
	if !allowUpload {
		writeErr(w, http.StatusForbidden, "upload disabled")
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	q := r.URL.Query()
	rawName := strings.TrimSpace(q.Get("name"))
	baseName := filepath.Base(rawName)
	if rawName == "" || baseName == "" || baseName == "." || baseName == ".." ||
		strings.ContainsAny(rawName, `/\`) || strings.ContainsRune(baseName, 0) {
		writeErr(w, http.StatusBadRequest, "invalid file name")
		return
	}

	uploadID := sanitizeUploadID(q.Get("id"))
	partPath := filepath.Join(dirTarget, ".hfsmini_part_"+uploadID+"_"+baseName)

	if q.Get("action") == "delete" {
		_ = os.Remove(partPath)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

	offset, err := strconv.ParseInt(q.Get("offset"), 10, 64)
	if err != nil || offset < 0 {
		writeErr(w, http.StatusBadRequest, "invalid offset")
		return
	}
	total, err := strconv.ParseInt(q.Get("total"), 10, 64)
	if err != nil || total < 0 || offset > total {
		writeErr(w, http.StatusBadRequest, "invalid total")
		return
	}

	var f *os.File
	if offset == 0 {
		f, err = os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	} else {
		fi, statErr := os.Stat(partPath)
		if statErr != nil {
			writeErr(w, http.StatusConflict, "upload part not found")
			return
		}
		if fi.Size() != offset {
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":         "offset mismatch",
				"actual_offset": fi.Size(),
			})
			return
		}
		f, err = os.OpenFile(partPath, os.O_WRONLY, 0644)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			_ = f.Close()
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	written, copyErr := io.Copy(f, r.Body)
	closeErr := f.Close()
	if copyErr != nil {
		writeErr(w, http.StatusInternalServerError, copyErr.Error())
		return
	}
	if closeErr != nil {
		writeErr(w, http.StatusInternalServerError, closeErr.Error())
		return
	}

	newOffset := offset + written
	if newOffset >= total {
		finalName, finalPath := uniqueUploadTarget(dirTarget, baseName)
		if err := os.Rename(partPath, finalPath); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"done":   true,
			"name":   finalName,
			"offset": newOffset,
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"done":   false,
		"offset": newOffset,
	})
}

func isValidEntryName(raw string) bool {
	if raw == "" || raw == "." || raw == ".." {
		return false
	}
	if strings.ContainsAny(raw, `/\<>:"|?*`) || strings.ContainsRune(raw, 0) {
		return false
	}
	return filepath.Base(raw) == raw
}

func serveDeleteEntry(w http.ResponseWriter, r *http.Request, rootDir, baseRelPath string, allowDelete bool) {
	if !allowDelete {
		writeErr(w, http.StatusForbidden, "delete disabled")
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	rawName := strings.TrimSpace(r.URL.Query().Get("name"))
	if !isValidEntryName(rawName) {
		writeErr(w, http.StatusBadRequest, "invalid file name")
		return
	}
	target, err := safeJoinAndCheck(rootDir, path.Join(baseRelPath, rawName))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if rootAbs, err := filepath.Abs(rootDir); err == nil && filepath.Clean(target) == filepath.Clean(rootAbs) {
		writeErr(w, http.StatusForbidden, "cannot delete root directory")
		return
	}
	if err := os.RemoveAll(target); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func serveRenameEntry(w http.ResponseWriter, r *http.Request, rootDir, baseRelPath string, allowRename bool) {
	if !allowRename {
		writeErr(w, http.StatusForbidden, "rename disabled")
		return
	}
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		OldName string `json:"old_name"`
		NewName string `json:"new_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	oldName := strings.TrimSpace(body.OldName)
	newName := strings.TrimSpace(body.NewName)
	if !isValidEntryName(oldName) || !isValidEntryName(newName) {
		writeErr(w, http.StatusBadRequest, "invalid file name")
		return
	}
	oldTarget, err := safeJoinAndCheck(rootDir, path.Join(baseRelPath, oldName))
	if err != nil {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}
	if rootAbs, err := filepath.Abs(rootDir); err == nil && filepath.Clean(oldTarget) == filepath.Clean(rootAbs) {
		writeErr(w, http.StatusForbidden, "cannot rename root directory")
		return
	}
	if oldName == newName {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": newName})
		return
	}
	newTarget := filepath.Join(filepath.Dir(oldTarget), newName)
	if _, statErr := os.Lstat(newTarget); statErr == nil && !strings.EqualFold(oldName, newName) {
		writeErr(w, http.StatusConflict, "target already exists")
		return
	}
	if err := os.Rename(oldTarget, newTarget); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": newName})
}
