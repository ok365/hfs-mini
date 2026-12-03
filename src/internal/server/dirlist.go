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

// serveDirectoryOrFile 处理静态目录列表渲染与文件下载（原生支持 Range）
func serveDirectoryOrFile(w http.ResponseWriter, r *http.Request, rootDir string, mountPrefix string, fullReqPath string, customMIMEs []config.MimeRule, disableIndex bool) {
	relPath := strings.TrimPrefix(fullReqPath, mountPrefix)
	target, err := safeJoinAndCheck(rootDir, relPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(target)
	if err != nil {
		http.NotFound(w, r)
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
		serveStreamZip(w, r, rootDir, relPath, target)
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
		fi, fiErr := entry.Info()
		if fiErr != nil {
			continue
		}
		name := entry.Name()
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
func serveStreamZip(w http.ResponseWriter, r *http.Request, rootDir, baseRelPath, dirTarget string) {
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
