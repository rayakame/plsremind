package main

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
)

//go:embed web
var web embed.FS

const security = "default-src 'none'; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

var contentTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".png":   "image/png",
	".svg":   "image/svg+xml",
	".txt":   "text/plain; charset=utf-8",
	".woff2": "font/woff2",
}

type asset struct {
	body        []byte
	contentType string
	version     string
}

type site struct {
	index, privacy, notFound []byte
	assets                   map[string]asset
}

// NewSite renders the page once, with the links of cfg, and serves it with its files.
func NewSite(cfg Config) (http.Handler, error) {
	assets, err := loadAssets()
	if err != nil {
		return nil, err
	}
	funcs := template.FuncMap{"asset": func(name string) (string, error) {
		file, ok := assets[name]
		if !ok {
			return "", fmt.Errorf("no asset %s", name)
		}
		return "/static/" + name + "?v=" + file.version, nil
	}}
	pages, err := template.New("").Funcs(funcs).ParseFS(web, "web/*.html.tmpl")
	if err != nil {
		return nil, err
	}
	s := &site{assets: assets}
	for name, out := range map[string]*[]byte{"index.html.tmpl": &s.index, "privacy.html.tmpl": &s.privacy, "404.html.tmpl": &s.notFound} {
		var page bytes.Buffer
		if err := pages.ExecuteTemplate(&page, name, cfg); err != nil {
			return nil, err
		}
		*out = page.Bytes()
	}
	return s, nil
}

var fontURL = regexp.MustCompile(`url\(/static/([^)?]+)\)`)

func loadAssets() (map[string]asset, error) {
	assets := map[string]asset{}
	var stylesheets []string
	err := fs.WalkDir(web, "web/static", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		contentType, ok := contentTypes[path.Ext(name)]
		if !ok {
			return nil
		}
		body, err := web.ReadFile(name)
		if err != nil {
			return err
		}
		key := strings.TrimPrefix(name, "web/static/")
		assets[key] = asset{body: body, contentType: contentType, version: fingerprint(body)}
		if path.Ext(name) == ".css" {
			stylesheets = append(stylesheets, key)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// So that the stylesheet's fingerprint changes whenever a file it refers to does.
	for _, key := range stylesheets {
		file := assets[key]
		var missing error
		file.body = fontURL.ReplaceAllFunc(file.body, func(match []byte) []byte {
			name := string(fontURL.FindSubmatch(match)[1])
			target, ok := assets[name]
			if !ok {
				missing = fmt.Errorf("%s refers to %s, which does not exist", key, name)
				return match
			}
			return []byte("url(/static/" + name + "?v=" + target.version + ")")
		})
		if missing != nil {
			return nil, missing
		}
		file.version = fingerprint(file.body)
		assets[key] = file
	}
	return assets, nil
}

func fingerprint(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:6])
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("Content-Security-Policy", security)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	header.Set("Cross-Origin-Opener-Policy", "same-origin")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		header.Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case r.URL.Path == "/":
		s.page(w, r, http.StatusOK, s.index)
	case r.URL.Path == "/privacy":
		s.page(w, r, http.StatusOK, s.privacy)
	case r.URL.Path == "/healthz":
		header.Set("Cache-Control", "no-store")
		header.Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			w.Write([]byte("ok\n"))
		}
	case r.URL.Path == "/robots.txt":
		s.file(w, r, "robots.txt")
	case strings.HasPrefix(r.URL.Path, "/static/"):
		s.file(w, r, strings.TrimPrefix(r.URL.Path, "/static/"))
	default:
		s.page(w, r, http.StatusNotFound, s.notFound)
	}
}

func (s *site) page(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	send(w, r, status, "text/html; charset=utf-8", "no-cache", fingerprint(body), body)
}

func (s *site) file(w http.ResponseWriter, r *http.Request, name string) {
	file, ok := s.assets[name]
	if !ok {
		s.page(w, r, http.StatusNotFound, s.notFound)
		return
	}
	cache := "public, max-age=3600"
	if r.URL.Query().Get("v") == file.version {
		cache = "public, max-age=31536000, immutable"
	}
	send(w, r, http.StatusOK, file.contentType, cache, file.version, file.body)
}

func send(w http.ResponseWriter, r *http.Request, status int, contentType, cache, version string, body []byte) {
	header := w.Header()
	header.Set("Content-Type", contentType)
	header.Set("Cache-Control", cache)
	if status == http.StatusOK {
		tag := `"` + version + `"`
		header.Set("ETag", tag)
		if r.Header.Get("If-None-Match") == tag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}
	header.Set("Content-Length", fmt.Sprint(len(body)))
	w.WriteHeader(status)
	if r.Method == http.MethodGet {
		w.Write(body)
	}
}
