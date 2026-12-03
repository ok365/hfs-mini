package server

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"hfs-mini/internal/config"
)

// withCacheControl 支持 3 种缓存模式：none（默认不缓存）、negotiate（协商缓存 304）、strong（强缓存）；管理端始终不缓存
func withCacheControl(cacheMode func() string, isAdmin func(*http.Request) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mode := "none"
		if cacheMode != nil && (isAdmin == nil || !isAdmin(r)) {
			mode = cacheMode()
		}
		switch mode {
		case "strong":
			w.Header().Set("Cache-Control", "public, max-age=86400")
		case "negotiate":
			w.Header().Set("Cache-Control", "no-cache")
		default:
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}
		next.ServeHTTP(w, r)
	})
}

// withCORS 按配置动态注入跨域响应头并处理 OPTIONS 预检请求（含 Chrome Private Network Access）
func withCORS(enabled func() bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if enabled != nil && enabled() {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "*")
			w.Header().Set("Access-Control-Allow-Private-Network", "true")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Length, Content-Range, Content-Disposition")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// withSecurityAndSAB 注入 nosniff，并按开关注入 SharedArrayBuffer 所需的跨源隔离头
func withSecurityAndSAB(enableSAB func() bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if enableSAB != nil && enableSAB() {
			w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
			w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
		}
		next.ServeHTTP(w, r)
	})
}

// withCustomHeaders 按用户规则为静态文件请求动态注入或覆盖自定义 HTTP Header（不作用于管理端）
func withCustomHeaders(rulesLookup func() []config.HeaderRule, isAdmin func(*http.Request) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rulesLookup != nil && (isAdmin == nil || !isAdmin(r)) {
			reqPath := r.URL.Path
			for _, rule := range rulesLookup() {
				if !rule.Enabled || strings.TrimSpace(rule.Name) == "" {
					continue
				}
				if matchHeaderPattern(rule.Pattern, reqPath) {
					w.Header().Set(strings.TrimSpace(rule.Name), rule.Value)
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func matchHeaderPattern(pattern string, reqPath string) bool {
	p := strings.TrimSpace(pattern)
	if p == "" || p == "*" {
		return true
	}
	if strings.HasPrefix(p, "*.") {
		ext := strings.ToLower(p[1:]) // ".wasm"
		return strings.EqualFold(filepath.Ext(reqPath), ext)
	}
	if strings.HasSuffix(p, "*") {
		prefix := strings.TrimSuffix(p, "*")
		return strings.HasPrefix(reqPath, prefix)
	}
	return reqPath == p
}

func isLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}

const (
	gzipMinLength       = 512              // < 512B 不压缩，参考 Nginx gzip_min_length
	bigFileGzipLevel6   = 20 * 1024 * 1024 // > 20MB 降级为 Level 6
	maxFileGzipLimit    = 50 * 1024 * 1024 // > 50MB 跳过实时压缩
)

// isCompressibleContentType 参考 Nginx gzip_types 白名单判断是否值得压缩
func isCompressibleContentType(ct string) bool {
	if ct == "" {
		return false
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(ct, ";", 2)[0]))
	if strings.HasPrefix(mediaType, "text/") {
		return true
	}
	if strings.HasSuffix(mediaType, "+json") || strings.HasSuffix(mediaType, "+xml") {
		return true
	}
	switch mediaType {
	case "application/javascript",
		"application/x-javascript",
		"application/json",
		"application/xml",
		"application/xhtml+xml",
		"application/rss+xml",
		"application/atom+xml",
		"application/wasm",
		"image/svg+xml",
		"image/x-icon",
		"image/vnd.microsoft.icon",
		"font/ttf",
		"font/otf",
		"application/vnd.ms-fontobject",
		"application/font-sfnt":
		return true
	}
	return false
}

var (
	gzipPoolBest = sync.Pool{
		New: func() any {
			gw, _ := gzip.NewWriterLevel(io.Discard, gzip.BestCompression)
			return gw
		},
	}
	gzipPoolDefault = sync.Pool{
		New: func() any {
			gw, _ := gzip.NewWriterLevel(io.Discard, gzip.DefaultCompression)
			return gw
		},
	}
)

type gzipResponseWriter struct {
	http.ResponseWriter
	gw          *gzip.Writer
	pool        *sync.Pool
	wroteHeader bool
	skipGzip    bool
	level       int
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true

	// 非 200 段、已编码、或非白名单 MIME 一律跳过
	if code < http.StatusOK || code >= http.StatusMultipleChoices ||
		code == http.StatusNoContent || code == http.StatusPartialContent ||
		g.Header().Get("Content-Encoding") != "" ||
		!isCompressibleContentType(g.Header().Get("Content-Type")) {
		g.skipGzip = true
	}

	// 检查 gzip_min_length（若已知 Content-Length 且小于 512B 则跳过）
	if !g.skipGzip {
		if clStr := g.Header().Get("Content-Length"); clStr != "" {
			if cl, err := strconv.ParseInt(clStr, 10, 64); err == nil && cl < gzipMinLength {
				g.skipGzip = true
			}
		}
	}

	if !g.skipGzip {
		g.Header().Del("Content-Length")
		g.Header().Del("Accept-Ranges")
		g.Header().Set("Content-Encoding", "gzip")
		g.Header().Add("Vary", "Accept-Encoding")

		p := &gzipPoolBest
		if g.level == gzip.DefaultCompression {
			p = &gzipPoolDefault
		}
		gw := p.Get().(*gzip.Writer)
		gw.Reset(g.ResponseWriter)
		g.gw = gw
		g.pool = p
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(p []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	if g.skipGzip || g.gw == nil {
		return g.ResponseWriter.Write(p)
	}
	return g.gw.Write(p)
}

func (g *gzipResponseWriter) Close() {
	if g.gw != nil {
		_ = g.gw.Close()
		g.gw.Reset(io.Discard)
		if g.pool != nil {
			g.pool.Put(g.gw)
		}
		g.gw = nil
	}
}

// withGzip 参考 Nginx gzip_types 白名单：按响应 Content-Type 精确压缩，跳过 Range 与过小/过大文件
func withGzip(next http.Handler, fileSizeLookup func(r *http.Request) int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "" ||
			!strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}

		level := gzip.BestCompression
		if fileSizeLookup != nil {
			sz := fileSizeLookup(r)
			if sz > maxFileGzipLimit || (sz > 0 && sz < gzipMinLength) {
				next.ServeHTTP(w, r)
				return
			}
			if sz > bigFileGzipLevel6 {
				level = gzip.DefaultCompression
			}
		}

		grw := &gzipResponseWriter{
			ResponseWriter: w,
			level:          level,
		}
		defer grw.Close()
		next.ServeHTTP(grw, r)
	})
}

// ensure io.Closer is imported cleanly
var _ io.Closer = (*gzip.Writer)(nil)

type accessLogger struct {
	mu       sync.Mutex
	filePath string
}

func newAccessLogger(logPath string) *accessLogger {
	return &accessLogger{filePath: logPath}
}

func (l *accessLogger) WriteLine(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line + "\n")
	_ = f.Close()
}

type statusCaptureWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (s *statusCaptureWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusCaptureWriter) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	n, err := s.ResponseWriter.Write(p)
	s.bytes += int64(n)
	return n, err
}

func (s *statusCaptureWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func withAccessLog(logger *accessLogger, enabled func() bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if logger == nil || enabled == nil || !enabled() {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		cw := &statusCaptureWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(cw, r)
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			host = r.RemoteAddr
		}
		line := fmt.Sprintf("[%s] %s %s %s %d %dB %s",
			start.Format("2006-01-02 15:04:05"),
			host, r.Method, r.URL.RequestURI(), cw.status, cw.bytes, time.Since(start).Round(time.Millisecond))
		logger.WriteLine(line)
	})
}

func rateLimitChunkSize(bytesPerSec int64) int {
	chunkSize := int(bytesPerSec / 10)
	if chunkSize < 1024 {
		return 1024
	}
	if chunkSize > 32*1024 {
		return 32 * 1024
	}
	return chunkSize
}

func waitRateLimit(ctx context.Context, transferredBytes, bytesPerSec int64, startTime time.Time) error {
	expected := time.Duration(float64(transferredBytes) / float64(bytesPerSec) * float64(time.Second))
	elapsed := time.Since(startTime)
	if expected <= elapsed {
		return nil
	}
	timer := time.NewTimer(expected - elapsed)
	select {
	case <-ctx.Done():
		timer.Stop()
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type rateLimitReader struct {
	io.ReadCloser
	ctx         context.Context
	bytesPerSec int64
	startTime   time.Time
	readBytes   int64
}

func (rr *rateLimitReader) Read(p []byte) (int, error) {
	if rr.bytesPerSec <= 0 {
		return rr.ReadCloser.Read(p)
	}
	maxRead := rateLimitChunkSize(rr.bytesPerSec)
	if len(p) > maxRead {
		p = p[:maxRead]
	}
	n, err := rr.ReadCloser.Read(p)
	rr.readBytes += int64(n)
	if n > 0 {
		if waitErr := waitRateLimit(rr.ctx, rr.readBytes, rr.bytesPerSec, rr.startTime); waitErr != nil && err == nil {
			return n, waitErr
		}
	}
	return n, err
}

type rateLimitWriter struct {
	http.ResponseWriter
	ctx         context.Context
	bytesPerSec int64
	startTime   time.Time
	sentBytes   int64
}

func (rw *rateLimitWriter) Write(p []byte) (int, error) {
	if rw.bytesPerSec <= 0 {
		return rw.ResponseWriter.Write(p)
	}
	chunkSize := rateLimitChunkSize(rw.bytesPerSec)

	written := 0
	for written < len(p) {
		end := written + chunkSize
		if end > len(p) {
			end = len(p)
		}
		n, err := rw.ResponseWriter.Write(p[written:end])
		written += n
		rw.sentBytes += int64(n)
		if err != nil {
			return written, err
		}
		if waitErr := waitRateLimit(rw.ctx, rw.sentBytes, rw.bytesPerSec, rw.startTime); waitErr != nil {
			return written, waitErr
		}
	}
	return written, nil
}

func (rw *rateLimitWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func withRateLimit(limitKBLookup func() int, isAdmin func(*http.Request) bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if limitKBLookup == nil || (isAdmin != nil && isAdmin(r)) {
			next.ServeHTTP(w, r)
			return
		}
		kb := limitKBLookup()
		if kb <= 0 {
			next.ServeHTTP(w, r)
			return
		}
		bytesPerSec := int64(kb) * 1024
		now := time.Now()
		if r.Body != nil && r.Body != http.NoBody {
			r.Body = &rateLimitReader{
				ReadCloser:  r.Body,
				ctx:         r.Context(),
				bytesPerSec: bytesPerSec,
				startTime:   now,
			}
		}
		rlw := &rateLimitWriter{
			ResponseWriter: w,
			ctx:            r.Context(),
			bytesPerSec:    bytesPerSec,
			startTime:      now,
		}
		next.ServeHTTP(rlw, r)
	})
}
