package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"hfs-mini/internal/config"
	"hfs-mini/internal/i18n"
	"hfs-mini/internal/pathutil"
	"hfs-mini/internal/version"
	"hfs-mini/web"
)

const htmlInitialLimit = 5000

var (
	dirTemplate = template.Must(template.ParseFS(web.FS, "templates/dir_list.html"))
	qrScriptJS  = func() template.JS {
		b, _ := web.FS.ReadFile("shared/qrcode.js")
		return template.JS(b)
	}()
	dirBufPool = sync.Pool{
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
	Version        string
	Homepage       string
	MountPrefix    string
	Breadcrumbs    []breadcrumbItem
	LocalIPs       []string
	InitialItems   []dirEntryView
	ExtraItemsJSON template.JS
	LocalesJSON    template.JS
	LangsJSON      template.JS
	QRScript       template.JS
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

// serveDirectoryOrFile 处理静态目录列表渲染与文件下载（原生支持 Range）
func serveDirectoryOrFile(w http.ResponseWriter, r *http.Request, rootDir string, mountPrefix string, fullReqPath string, customMIMEs []config.MimeRule, disableIndex bool, allowDotfiles bool) {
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
		http.ServeFile(w, r, target)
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

	if !disableIndex && r.URL.Query().Get("HFSminiView") != "list" {
		indexFile := filepath.Join(target, "index.html")
		if idxInfo, idxErr := os.Stat(indexFile); idxErr == nil && !idxInfo.IsDir() {
			http.ServeFile(w, r, indexFile)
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

	extraBytes, _ := json.Marshal(extra)
	localesBytes, _ := json.Marshal(i18n.AllBundles())
	langsBytes, _ := json.Marshal(i18n.Supported)

	data := dirTemplateData{
		Title:          fullReqPath,
		DefaultLang:    i18n.MatchAcceptLanguage(r.Header.Get("Accept-Language")),
		Version:        version.Version,
		Homepage:       version.Homepage,
		MountPrefix:    mountPrefix,
		Breadcrumbs:    buildBreadcrumbs(fullReqPath),
		LocalIPs:       pathutil.GetLocalIPs(),
		InitialItems:   initial,
		ExtraItemsJSON: template.JS(extraBytes),
		LocalesJSON:    template.JS(localesBytes),
		LangsJSON:      template.JS(langsBytes),
		QRScript:       qrScriptJS,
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
	lang := ""
	if r != nil {
		lang = i18n.MatchAcceptLanguage(r.Header.Get("Accept-Language"))
	}
	title := "404 - Page Not Found"
	desc := "The requested file or directory could not be found."
	ghLabel := "GitHub Open Source"
	siteLabel := "HFS mini Website"
	switch lang {
	case "zh-CN":
		title = "404 - 页面未找到"
		desc = "请求的文件或目录不存在。"
		ghLabel = "GitHub 开源项目"
		siteLabel = "HFS mini 网站"
	case "zh-TW":
		title = "404 - 找不到頁面"
		desc = "請求的檔案或目錄不存在。"
		ghLabel = "GitHub 開源專案"
		siteLabel = "HFS mini 網站"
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
  :root { color-scheme: light dark; --bg: #f6f8fa; --card: #fff; --text: #1f2328; --muted: #656d76; --border: #d0d7de; --accent: #0969da; }
  @media (prefers-color-scheme: dark) { :root { --bg: #0d1117; --card: #161b22; --text: #e6edf3; --muted: #8b949e; --border: #30363d; --accent: #58a6ff; } }
  * { box-sizing: border-box; }
  body { margin: 0; min-height: 100vh; display: flex; flex-direction: column; justify-content: space-between; align-items: center; padding: 32px 16px; background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; }
  .box { margin: auto 0; max-width: 460px; width: 100%%; background: var(--card); border: 1px solid var(--border); border-radius: 12px; padding: 36px 28px; text-align: center; }
  .code { font-size: 56px; font-weight: 700; line-height: 1; letter-spacing: -0.02em; color: var(--accent); margin-bottom: 12px; }
  h1 { margin: 0 0 8px; font-size: 20px; font-weight: 600; }
  p { margin: 0; color: var(--muted); font-size: 14px; line-height: 1.6; }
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
  </div>
  <footer>
    <a href="https://github.com/ok365/hfs-mini" target="_blank" rel="noopener">%s</a>
    <a href="%s" target="_blank" rel="noopener">%s</a>
  </footer>
</body>
</html>`, template.HTMLEscapeString(lang), template.HTMLEscapeString(title), template.HTMLEscapeString(title), template.HTMLEscapeString(desc), template.HTMLEscapeString(ghLabel), template.HTMLEscapeString(version.Homepage), template.HTMLEscapeString(siteLabel))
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
