package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func newSite(t *testing.T, cfg Config) http.Handler {
	t.Helper()
	if cfg.DashboardURL == "" {
		cfg.DashboardURL = "https://app.example.com"
	}
	handler, err := NewSite(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return handler
}

func get(t *testing.T, handler http.Handler, method, target string) (*http.Response, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
	response := recorder.Result()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}

var references = regexp.MustCompile(`(?:href|src|content)="([^"]+)"|url\(([^)]+)\)`)

func referencesIn(body string) []string {
	var found []string
	for _, match := range references.FindAllStringSubmatch(body, -1) {
		ref := match[1] + match[2]
		found = append(found, strings.Trim(ref, `'"`))
	}
	return found
}

func TestIndexLinksTheDashboard(t *testing.T) {
	response, body := get(t, newSite(t, Config{DashboardURL: "https://dash.example.com"}), http.MethodGet, "/")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status %d", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type %q", got)
	}
	if strings.Count(body, `href="https://dash.example.com"`) < 3 {
		t.Errorf("the dashboard is linked fewer than three times:\n%s", body)
	}
}

func TestIndexWithoutDiscordShowsNoDiscordLink(t *testing.T) {
	_, body := get(t, newSite(t, Config{}), http.MethodGet, "/")
	if strings.Contains(strings.ToLower(body), "discord.gg") || strings.Contains(body, ">Join the Discord<") || strings.Contains(body, "Support Discord") {
		t.Errorf("a Discord link without an invite:\n%s", body)
	}
}

func TestIndexWithDiscordLinksTheInvite(t *testing.T) {
	_, body := get(t, newSite(t, Config{DiscordURL: "https://discord.gg/example"}), http.MethodGet, "/")
	if strings.Count(body, `href="https://discord.gg/example"`) < 3 {
		t.Errorf("the invite is linked fewer than three times:\n%s", body)
	}
}

func TestIndexEscapesTheLinks(t *testing.T) {
	_, body := get(t, newSite(t, Config{DiscordURL: `https://discord.gg/a"><script>`}), http.MethodGet, "/")
	if strings.Contains(body, "<script>") {
		t.Errorf("a link broke out of its attribute:\n%s", body)
	}
}

func TestEveryLocalReferenceResolves(t *testing.T) {
	site := newSite(t, Config{DiscordURL: "https://discord.gg/example"})
	_, body := get(t, site, http.MethodGet, "/")
	seen := map[string]bool{}
	queue := referencesIn(body)
	for len(queue) > 0 {
		ref := queue[0]
		queue = queue[1:]
		if !strings.HasPrefix(ref, "/") || seen[ref] {
			continue
		}
		seen[ref] = true
		response, content := get(t, site, http.MethodGet, ref)
		if response.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d", ref, response.StatusCode)
			continue
		}
		if contentType := response.Header.Get("Content-Type"); strings.HasPrefix(contentType, "text/css") || strings.HasPrefix(contentType, "text/html") {
			queue = append(queue, referencesIn(content)...)
		}
	}
	for _, want := range []string{"/static/styles.css", "/static/fonts/inter-latin-wght.woff2", "/static/img/wordmark.svg"} {
		found := false
		for ref := range seen {
			if strings.HasPrefix(ref, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s is never referenced", want)
		}
	}
}

func TestNothingIsLoadedFromAnotherHost(t *testing.T) {
	site := newSite(t, Config{DiscordURL: "https://discord.gg/example"})
	_, body := get(t, site, http.MethodGet, "/")
	allowed := map[string]bool{"app.example.com": true, "discord.gg": true, "github.com": true, "plsremind.com": true}
	for _, ref := range referencesIn(body) {
		parsed, err := url.Parse(ref)
		if err != nil {
			t.Errorf("%q: %v", ref, err)
			continue
		}
		if parsed.Host != "" && !allowed[parsed.Host] {
			t.Errorf("reference to another host: %s", ref)
		}
	}
	if strings.Contains(body, "<script") {
		t.Error("the page carries a script")
	}
	_, css := get(t, site, http.MethodGet, "/static/styles.css")
	for _, ref := range referencesIn(css) {
		if strings.Contains(ref, "//") {
			t.Errorf("the stylesheet loads from another host: %s", ref)
		}
	}
}

func TestPrivacyPolicy(t *testing.T) {
	response, body := get(t, newSite(t, Config{}), http.MethodGet, "/privacy")
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status %d", response.StatusCode)
	}
	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type %q", got)
	}
	for _, want := range []string{"<h1>Privacy policy</h1>", `href="mailto:mail@rayakame.dev"`, `href="https://app.example.com"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestPrivacyPolicyNamesTheConfiguredDashboard(t *testing.T) {
	_, body := get(t, newSite(t, Config{DashboardURL: "https://dash.example.com"}), http.MethodGet, "/privacy")
	if strings.Contains(body, "app.plsremind.com") {
		t.Error("the policy names app.plsremind.com instead of the configured dashboard")
	}
	if strings.Count(body, "dash.example.com") < 4 {
		t.Errorf("the configured dashboard is named fewer than four times:\n%s", body)
	}
}

func TestPagesLinkThePrivacyPolicy(t *testing.T) {
	site := newSite(t, Config{})
	for _, target := range []string{"/", "/privacy"} {
		_, body := get(t, site, http.MethodGet, target)
		if !strings.Contains(body, `href="/privacy"`) {
			t.Errorf("%s does not link the privacy policy", target)
		}
	}
}

func TestPrivacyPolicyLoadsNothingFromAnotherHost(t *testing.T) {
	_, body := get(t, newSite(t, Config{}), http.MethodGet, "/privacy")
	if strings.Contains(body, "<script") {
		t.Error("the page carries a script")
	}
	for _, match := range regexp.MustCompile(`(?:src|srcset)="([^"]+)"|<link rel="(?:stylesheet|icon|apple-touch-icon|preload)"[^>]*href="([^"]+)"`).FindAllStringSubmatch(body, -1) {
		if ref := match[1] + match[2]; !strings.HasPrefix(ref, "/") {
			t.Errorf("loaded from elsewhere: %s", ref)
		}
	}
}

func TestSecurityHeaders(t *testing.T) {
	site := newSite(t, Config{})
	for _, target := range []string{"/", "/static/styles.css", "/missing"} {
		response, _ := get(t, site, http.MethodGet, target)
		csp := response.Header.Get("Content-Security-Policy")
		for _, want := range []string{"default-src 'none'", "style-src 'self'", "font-src 'self'", "img-src 'self'", "frame-ancestors 'none'", "base-uri 'none'", "form-action 'none'"} {
			if !strings.Contains(csp, want) {
				t.Errorf("%s: CSP %q lacks %q", target, csp, want)
			}
		}
		if got := response.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options %q", target, got)
		}
		if got := response.Header.Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
			t.Errorf("%s: Referrer-Policy %q", target, got)
		}
		if got := response.Header.Get("Permissions-Policy"); got == "" || strings.Contains(got, "interest-cohort") {
			t.Errorf("%s: Permissions-Policy %q", target, got)
		}
	}
}

func TestFingerprintedAssetsAreCachedForever(t *testing.T) {
	site := newSite(t, Config{})
	_, body := get(t, site, http.MethodGet, "/")
	var stylesheet string
	for _, ref := range referencesIn(body) {
		if strings.HasPrefix(ref, "/static/styles.css?v=") {
			stylesheet = ref
		}
	}
	if stylesheet == "" {
		t.Fatal("the stylesheet is not fingerprinted")
	}
	response, _ := get(t, site, http.MethodGet, stylesheet)
	if got := response.Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("fingerprinted: Cache-Control %q", got)
	}
	response, _ = get(t, site, http.MethodGet, "/static/styles.css?v=stale")
	if got := response.Header.Get("Cache-Control"); strings.Contains(got, "immutable") {
		t.Errorf("an outdated fingerprint is cached forever: %q", got)
	}
	response, _ = get(t, site, http.MethodGet, "/")
	if got := response.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("page: Cache-Control %q", got)
	}
}

func TestUnknownPathsAreNotFound(t *testing.T) {
	site := newSite(t, Config{})
	for _, target := range []string{"/missing", "/static/", "/static/nope.css", "/index.html.tmpl", "/static/../go.mod"} {
		response, body := get(t, site, http.MethodGet, target)
		if response.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status %d", target, response.StatusCode)
		}
		if target == "/missing" && !strings.Contains(body, `href="/"`) {
			t.Errorf("the 404 page leads nowhere:\n%s", body)
		}
	}
}

func TestOnlyReading(t *testing.T) {
	site := newSite(t, Config{})
	response, _ := get(t, site, http.MethodPost, "/")
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d", response.StatusCode)
	}
	if got := response.Header.Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow %q", got)
	}
	response, body := get(t, site, http.MethodHead, "/")
	if response.StatusCode != http.StatusOK || body != "" {
		t.Errorf("HEAD: status %d, body %d bytes", response.StatusCode, len(body))
	}
}

func TestHealth(t *testing.T) {
	response, body := get(t, newSite(t, Config{}), http.MethodGet, "/healthz")
	if response.StatusCode != http.StatusOK || strings.TrimSpace(body) != "ok" {
		t.Errorf("status %d, body %q", response.StatusCode, body)
	}
}

func TestHeadTellsTheLength(t *testing.T) {
	site := newSite(t, Config{})
	for _, target := range []string{"/", "/privacy", "/missing", "/static/styles.css"} {
		got, body := get(t, site, http.MethodGet, target)
		head, _ := get(t, site, http.MethodHead, target)
		want := fmt.Sprint(len(body))
		if got.Header.Get("Content-Length") != want || head.Header.Get("Content-Length") != want {
			t.Errorf("%s: GET %q, HEAD %q, want %s", target, got.Header.Get("Content-Length"), head.Header.Get("Content-Length"), want)
		}
	}
}

func TestUnchangedContentIsNotSentAgain(t *testing.T) {
	site := newSite(t, Config{})
	for _, target := range []string{"/", "/static/styles.css"} {
		first, _ := get(t, site, http.MethodGet, target)
		tag := first.Header.Get("ETag")
		if tag == "" {
			t.Errorf("%s: no ETag", target)
			continue
		}
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("If-None-Match", tag)
		site.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusNotModified || recorder.Body.Len() != 0 {
			t.Errorf("%s: status %d with %d bytes for an unchanged copy", target, recorder.Code, recorder.Body.Len())
		}
		request = httptest.NewRequest(http.MethodGet, target, nil)
		request.Header.Set("If-None-Match", `"stale"`)
		recorder = httptest.NewRecorder()
		site.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusOK {
			t.Errorf("%s: status %d for a stale copy", target, recorder.Code)
		}
	}
}
