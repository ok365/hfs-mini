package server

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"hfs-mini/internal/config"
)

// builtinMIME 内置标准高频后缀 MIME 映射表，优先级高于操作系统注册表
var builtinMIME = map[string]string{
	// Web 核心
	".html":        "text/html; charset=utf-8",
	".htm":         "text/html; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".cjs":         "text/javascript; charset=utf-8",
	".jsx":         "text/javascript; charset=utf-8",
	".ts":          "text/plain; charset=utf-8",
	".tsx":         "text/plain; charset=utf-8",
	".json":        "application/json; charset=utf-8",
	".map":         "application/json; charset=utf-8",
	".webmanifest": "application/manifest+json; charset=utf-8",
	".wasm":        "application/wasm",
	".xml":         "application/xml; charset=utf-8",
	".xhtml":       "application/xhtml+xml; charset=utf-8",

	// 字体
	".woff2": "font/woff2",
	".woff":  "font/woff",
	".ttf":   "font/ttf",
	".otf":   "font/otf",
	".eot":   "application/vnd.ms-fontobject",

	// 图片
	".svg":  "image/svg+xml; charset=utf-8",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".avif": "image/avif",
	".apng": "image/apng",
	".ico":  "image/x-icon",
	".bmp":  "image/bmp",

	// 音频
	".mp3":  "audio/mpeg",
	".m4a":  "audio/mp4",
	".aac":  "audio/aac",
	".ogg":  "audio/ogg",
	".opus": "audio/opus",
	".flac": "audio/flac",
	".wav":  "audio/wav",

	// 视频与流媒体
	".mp4":  "video/mp4",
	".m4v":  "video/mp4",
	".webm": "video/webm",
	".mkv":  "video/x-matroska",
	".mov":  "video/quicktime",
	".avi":  "video/x-msvideo",
	".m3u8": "application/vnd.apple.mpegurl",
	".mpd":  "application/dash+xml",

	// 文档与压缩包
	".pdf":  "application/pdf",
	".zip":  "application/zip",
	".gz":   "application/gzip",
	".7z":   "application/x-7z-compressed",
	".tar":  "application/x-tar",
	".wasm.gz": "application/wasm",

	// 结构化/代码文本（默认 UTF-8）
	".md":       "text/markdown; charset=utf-8",
	".markdown": "text/markdown; charset=utf-8",
	".yml":      "text/yaml; charset=utf-8",
	".yaml":     "text/yaml; charset=utf-8",
	".toml":     "text/plain; charset=utf-8",
	".ini":      "text/plain; charset=utf-8",
	".conf":     "text/plain; charset=utf-8",
	".env":      "text/plain; charset=utf-8",
	".sql":      "text/plain; charset=utf-8",
	".sh":       "text/plain; charset=utf-8",
	".bat":      "text/plain; charset=utf-8",
	".ps1":      "text/plain; charset=utf-8",
	".py":       "text/plain; charset=utf-8",
	".go":       "text/plain; charset=utf-8",
	".rs":       "text/plain; charset=utf-8",
	".java":     "text/plain; charset=utf-8",
	".c":        "text/plain; charset=utf-8",
	".cpp":      "text/plain; charset=utf-8",
	".h":        "text/plain; charset=utf-8",
}

// resolveContentType 依次检查自定义 MIME、内置标准表以及纯文本 UTF-8 检测
func resolveContentType(filePath string, custom []config.MimeRule) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext == "" {
		return ""
	}

	for _, r := range custom {
		re := strings.ToLower(strings.TrimSpace(r.Ext))
		if re != "" && !strings.HasPrefix(re, ".") {
			re = "." + re
		}
		if re == ext && strings.TrimSpace(r.ContentType) != "" {
			return strings.TrimSpace(r.ContentType)
		}
	}

	if ct, ok := builtinMIME[ext]; ok {
		return ct
	}

	// 纯文本与日志类：检测前 4KB 是否为合法 UTF-8，避免把老旧 GBK 文件强制标成 UTF-8
	switch ext {
	case ".txt", ".log", ".csv":
		if isLikelyUTF8(filePath) {
			return "text/plain; charset=utf-8"
		}
		return "text/plain"
	}
	return ""
}

func isLikelyUTF8(filePath string) bool {
	f, err := os.Open(filePath)
	if err != nil {
		return true
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return true
	}
	if n == 0 {
		return true
	}
	// 截断末尾可能不完整的多字节 UTF-8 序列再校验
	sample := buf[:n]
	for len(sample) > 0 && !utf8.Valid(sample) && len(buf[:n])-len(sample) < 3 {
		sample = sample[:len(sample)-1]
	}
	return utf8.Valid(sample)
}
