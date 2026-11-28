// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// The tests in this file serve a small book built in memory, so the routing,
// caching and agent-facing contracts are checked with or without the real
// site. The tests that read the built book skip when it is absent; these do
// not.

const fixtureIndex = `{
	"origin": "https://aaai.example",
	"title": "AI as an Infrastructure",
	"summary": "A book.",
	"editions": {
		"en": {"title": "AI as an Infrastructure", "summary": "A book.", "defaultSection": "Front matter"},
		"zh": {"title": "AI 即基础设施", "summary": "一本书。", "defaultSection": "前言"}
	},
	"pages": [
		{"path": "/en/", "lang": "en", "title": "Home", "section": "Front matter", "markdown": "/en/index.md"},
		{"path": "/en/foundations/scaling", "lang": "en", "title": "Scaling", "section": "Foundations", "markdown": "/en/foundations/scaling.md"},
		{"path": "/zh/", "lang": "zh", "title": "首页", "section": "前言", "markdown": "/zh/index.md"}
	]
}`

func gzipped(t *testing.T, s string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write([]byte(s)); err != nil {
		t.Fatalf("gzip: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

// fixtureBook is a built book in miniature: pages with and without a
// precompressed sibling, an asset, a build file, Markdown twins, the page
// index, and the not-found page.
func fixtureBook(t *testing.T) fstest.MapFS {
	t.Helper()
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		"en/index.html":               file("<h1>Home</h1>"),
		"en/index.html.gz":            {Data: gzipped(t, "<h1>Home</h1>")},
		"en/index.md":                 file("# Home\n"),
		"en/foundations.html":         file("<h1>Foundations</h1>"),
		"en/foundations/scaling.html": file("<h1>Scaling</h1>"),
		"en/foundations/scaling.md":   file("# Scaling\n"),
		"en/search.json":              file(`{"docs":[]}`),
		"en/search.json.gz":           {Data: gzipped(t, `{"docs":[]}`)},
		"zh/index.html":               file("<h1>首页</h1>"),
		"zh/index.md":                 file("# 首页\n"),
		"favicon.svg":                 file("<svg/>"),
		"chunk-abc.js":                file("console.log(1)"),
		"agentweb.json":               file(fixtureIndex),
		"404.html":                    file("<h1>Not found</h1>"),
		"404.html.gz":                 {Data: gzipped(t, "<h1>Not found</h1>")},
		"en/figures/diagram.png":      file("png"),
	}
}

// useBook serves fsys as the embedded book for one test. It rebuilds the state
// init derives from the tree and restores the real one afterwards.
func useBook(t *testing.T, fsys fs.FS) {
	t.Helper()
	prevBook, prevEtags, prevBody, prevGz := book, etags, notFoundBody, notFoundGz
	t.Cleanup(func() { book, etags, notFoundBody, notFoundGz = prevBook, prevEtags, prevBody, prevGz })

	book = fsys
	etags = map[string]string{}
	_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasSuffix(p, ".gz") {
			etags[p] = `"tag-` + strings.ReplaceAll(p, "/", "-") + `"`
		}
		return nil
	})
	notFoundBody, _ = fs.ReadFile(fsys, notFoundFile)
	notFoundGz, _ = fs.ReadFile(fsys, notFoundFile+".gz")
}

func request(h http.Handler, method, target string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

var serveHandler = http.HandlerFunc(serve)

func TestFixtureServing(t *testing.T) {
	useBook(t, fixtureBook(t))

	for _, tc := range []struct {
		path     string
		status   int
		location string
		ctype    string
		cache    string
		body     string
	}{
		{"/en/", 200, "", "text/html; charset=utf-8", "no-cache", "<h1>Home</h1>"},
		{"/en", 301, "/en/", "", "", ""},
		{"/en/foundations", 200, "", "text/html; charset=utf-8", "no-cache", "<h1>Foundations</h1>"},
		{"/en/foundations/", 301, "/en/foundations", "", "", ""},
		{"/en/foundations/scaling", 200, "", "text/html; charset=utf-8", "no-cache", "<h1>Scaling</h1>"},
		{"/en/foundations/scaling.md", 200, "", "text/markdown; charset=utf-8", "no-cache", "# Scaling\n"},
		{"/en/search.json", 200, "", "application/json; charset=utf-8", "no-cache", `{"docs":[]}`},
		{"/en/index.html", 301, "/en/", "", "", ""},
		{"/en/foundations/index.html", 301, "/en/foundations/", "", "", ""},
		{"/en/foundations/scaling.html", 301, "/en/foundations/scaling", "", "", ""},
		{"/favicon.svg", 200, "", "image/svg+xml", "public, max-age=31536000", "<svg/>"},
		{"/chunk-abc.js", 200, "", "text/javascript; charset=utf-8", "public, max-age=31536000", "console.log(1)"},
		{"/en/figures/diagram.png", 200, "", "image/png", "public, max-age=31536000", "png"},
		{"/en/p3-reasoning/15-inference-time-scaling", 301, "/en/reasoning/inference-time-scaling", "", "", ""},
		{"/zh/p3-reasoning/training-agents-to-act", 301, "/zh/orchestration/training-agents-to-act", "", "", ""},
		{"/", 302, "/en/", "", "", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := request(serveHandler, "GET", tc.path, nil)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			if got := w.Header().Get("Location"); got != tc.location {
				t.Errorf("Location = %q, want %q", got, tc.location)
			}
			if tc.ctype != "" && w.Header().Get("Content-Type") != tc.ctype {
				t.Errorf("Content-Type = %q, want %q", w.Header().Get("Content-Type"), tc.ctype)
			}
			if tc.cache != "" && w.Header().Get("Cache-Control") != tc.cache {
				t.Errorf("Cache-Control = %q, want %q", w.Header().Get("Cache-Control"), tc.cache)
			}
			if tc.body != "" && w.Body.String() != tc.body {
				t.Errorf("body = %q, want %q", w.Body.String(), tc.body)
			}
		})
	}
}

// TestFixtureUnknownPaths: a content URL that matches nothing is a 404 page
// that search engines are told to skip; a missing asset is a plain 404; and the
// not-found page and precompressed siblings are never served under their own
// names.
func TestFixtureUnknownPaths(t *testing.T) {
	useBook(t, fixtureBook(t))

	for _, p := range []string{"/en/nope", "/zh/nope/deeper", "/404", "/en/search.json.gz", "/en/index.html.gz"} {
		w := request(serveHandler, "GET", p, nil)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", p, w.Code)
			continue
		}
		if got := w.Header().Get("X-Robots-Tag"); got != "noindex" {
			t.Errorf("%s: X-Robots-Tag = %q, want noindex", p, got)
		}
		if !strings.Contains(w.Body.String(), "Not found") {
			t.Errorf("%s: body = %q, want the build's not-found page", p, w.Body.String())
		}
	}

	// The legacy .html spelling is canonicalized before the lookup, so the
	// not-found page is never reachable under its own file name.
	w := request(serveHandler, "GET", "/404.html", nil)
	if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != "/404" {
		t.Errorf("/404.html: %d %q, want a 301 to /404", w.Code, w.Header().Get("Location"))
	}

	w = request(serveHandler, "GET", "/en/figures/missing.png", nil)
	if w.Code != http.StatusNotFound || strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Errorf("missing asset: %d %q, want a plain 404, not the HTML page", w.Code, w.Header().Get("Content-Type"))
	}
}

func TestFixtureNotFoundNegotiatesGzip(t *testing.T) {
	useBook(t, fixtureBook(t))

	w := request(serveHandler, "GET", "/en/nope", map[string]string{"Accept-Encoding": "gzip, br"})
	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", w.Header().Get("Content-Encoding"))
	}
	if got := w.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
	if got := gunzip(t, w.Body.Bytes()); got != "<h1>Not found</h1>" {
		t.Errorf("decoded body = %q", got)
	}
	if w.Header().Get("Content-Length") != strconv.Itoa(w.Body.Len()) {
		t.Errorf("Content-Length = %q, body is %d bytes", w.Header().Get("Content-Length"), w.Body.Len())
	}

	plain := request(serveHandler, "GET", "/en/nope", nil)
	if plain.Header().Get("Content-Encoding") != "" || plain.Body.String() != "<h1>Not found</h1>" {
		t.Errorf("without Accept-Encoding: %q encoded %q", plain.Body.String(), plain.Header().Get("Content-Encoding"))
	}
}

// TestFixtureBareCheckoutNotFound: with no built site the status still holds
// and the body points home.
func TestFixtureBareCheckoutNotFound(t *testing.T) {
	useBook(t, fstest.MapFS{".gitkeep": {}})
	w := request(serveHandler, "GET", "/en/anything", nil)
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), `<a href="/en/">`) {
		t.Fatalf("bare checkout: %d %q, want a 404 linking home", w.Code, w.Body.String())
	}
}

func gunzip(t *testing.T, b []byte) string {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer func() {
		if err := zr.Close(); err != nil {
			t.Errorf("close gzip reader: %v", err)
		}
	}()
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gunzip: %v", err)
	}
	return string(out)
}

// TestFixturePrecompressedAndValidators: a client that accepts gzip gets the
// build-time sibling with its own validator, others get the file, and a
// matching If-None-Match is a 304 for each variant.
func TestFixturePrecompressedAndValidators(t *testing.T) {
	useBook(t, fixtureBook(t))

	plain := request(serveHandler, "GET", "/en/", nil)
	if plain.Header().Get("Content-Encoding") != "" || plain.Body.String() != "<h1>Home</h1>" {
		t.Fatalf("plain: encoding %q body %q", plain.Header().Get("Content-Encoding"), plain.Body.String())
	}
	tag := plain.Header().Get("ETag")
	if tag != `"tag-en-index.html"` {
		t.Fatalf("ETag = %q", tag)
	}
	if got := plain.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}

	zipped := request(serveHandler, "GET", "/en/", map[string]string{"Accept-Encoding": "gzip"})
	if zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q, want gzip", zipped.Header().Get("Content-Encoding"))
	}
	gzTag := zipped.Header().Get("ETag")
	if gzTag != `"tag-en-index.html-gz"` || gzTag == tag {
		t.Errorf("gzip ETag = %q, want a distinct -gz validator", gzTag)
	}
	if got := gunzip(t, zipped.Body.Bytes()); got != "<h1>Home</h1>" {
		t.Errorf("decoded = %q", got)
	}

	for _, v := range []struct{ accept, tag string }{{"", tag}, {"gzip", gzTag}} {
		hdr := map[string]string{"If-None-Match": v.tag}
		if v.accept != "" {
			hdr["Accept-Encoding"] = v.accept
		}
		if w := request(serveHandler, "GET", "/en/", hdr); w.Code != http.StatusNotModified {
			t.Errorf("If-None-Match %s with Accept-Encoding %q: status %d, want 304", v.tag, v.accept, w.Code)
		}
	}

	// A text page with no sibling is served plain to a client that accepts gzip.
	w := request(serveHandler, "GET", "/zh/", map[string]string{"Accept-Encoding": "gzip"})
	if w.Header().Get("Content-Encoding") != "" || w.Body.String() != "<h1>首页</h1>" {
		t.Errorf("page without a sibling: encoding %q body %q", w.Header().Get("Content-Encoding"), w.Body.String())
	}
	// A binary type is never marked as varying by encoding.
	if w := request(serveHandler, "GET", "/en/figures/diagram.png", map[string]string{"Accept-Encoding": "gzip"}); w.Header().Get("Vary") != "" {
		t.Errorf("png Vary = %q, want none", w.Header().Get("Vary"))
	}
}

// noSeekFS wraps an FS so its files cannot seek, as a file from a source other
// than the embedded tree might not.
type noSeekFS struct{ fs.FS }

type readOnlyFile struct{ f fs.File }

func (r readOnlyFile) Stat() (fs.FileInfo, error) { return r.f.Stat() }
func (r readOnlyFile) Read(b []byte) (int, error) { return r.f.Read(b) }
func (r readOnlyFile) Close() error               { return r.f.Close() }

func (n noSeekFS) Open(name string) (fs.File, error) {
	f, err := n.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return readOnlyFile{f}, nil
}

// vanishingFS reports a file in Stat and then fails to open it, as when the
// tree changes between the lookup and the read.
type vanishingFS struct {
	fs.FS
	name string
}

func (v vanishingFS) Open(name string) (fs.File, error) {
	if name == v.name {
		return nil, errors.New("open failed")
	}
	return v.FS.Open(name)
}

func (v vanishingFS) Stat(name string) (fs.FileInfo, error) { return fs.Stat(v.FS, name) }

// TestFixtureUnreadableFilesFallBackToNotFound: a file the server cannot read
// back is not served half-written; the request ends at the not-found page.
func TestFixtureUnreadableFilesFallBackToNotFound(t *testing.T) {
	for name, fsys := range map[string]fs.FS{
		"not seekable": noSeekFS{fixtureBook(t)},
		"open fails":   vanishingFS{FS: fixtureBook(t), name: "en/foundations.html"},
	} {
		t.Run(name, func(t *testing.T) {
			useBook(t, fsys)
			if w := request(serveHandler, "GET", "/en/foundations", nil); w.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404", w.Code)
			}
		})
	}
}

func TestProbesAndReadiness(t *testing.T) {
	useBook(t, fixtureBook(t))
	prev := dbPing
	t.Cleanup(func() { dbPing = prev })

	dbPing = nil
	for _, p := range []string{"/healthz", "/readyz"} {
		w := request(serveHandler, "GET", p, nil)
		if w.Code != 200 || w.Body.String() != "ok\n" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %q cache %q", p, w.Code, w.Body.String(), w.Header().Get("Cache-Control"))
		}
	}

	var deadline bool
	dbPing = func(ctx context.Context) error {
		_, deadline = ctx.Deadline()
		return nil
	}
	if w := request(serveHandler, "GET", "/readyz", nil); w.Code != 200 || !deadline {
		t.Errorf("ready database: %d, deadline set = %v, want 200 with a bounded ping", w.Code, deadline)
	}

	dbPing = func(context.Context) error { return errors.New("down") }
	w := request(serveHandler, "GET", "/readyz", nil)
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "down") {
		t.Errorf("unreachable database: %d %q, want 503 without the cause", w.Code, w.Body.String())
	}
	// Liveness never depends on the database.
	if w := request(serveHandler, "GET", "/healthz", nil); w.Code != 200 {
		t.Errorf("/healthz with the database down = %d, want 200", w.Code)
	}
}

func TestApexTargetFollowsTheLanguageCookie(t *testing.T) {
	useBook(t, fixtureBook(t))
	for _, tc := range []struct{ cookie, want string }{
		{"", "/en/"},
		{"lang=en", "/en/"},
		{"lang=zh", "/zh/"},
		{"lang=fr", "/en/"},
	} {
		hdr := map[string]string{}
		if tc.cookie != "" {
			hdr["Cookie"] = tc.cookie
		}
		w := request(serveHandler, "GET", "/", hdr)
		if w.Code != http.StatusFound || w.Header().Get("Location") != tc.want || w.Header().Get("Vary") != "Cookie" {
			t.Errorf("cookie %q: %d %q vary %q, want 302 to %s varying on Cookie",
				tc.cookie, w.Code, w.Header().Get("Location"), w.Header().Get("Vary"), tc.want)
		}
	}
}

func TestContentTypeAndCompressible(t *testing.T) {
	for _, tc := range []struct {
		name, ctype string
		compress    bool
	}{
		{"a.html", "text/html; charset=utf-8", true},
		{"a.css", "text/css; charset=utf-8", true},
		{"a.js", "text/javascript; charset=utf-8", true},
		{"a.json", "application/json; charset=utf-8", true},
		{"a.svg", "image/svg+xml", true},
		{"a.png", "image/png", false},
		{"a.jpg", "image/jpeg", false},
		{"a.jpeg", "image/jpeg", false},
		{"a.webp", "image/webp", false},
		{"a.woff2", "font/woff2", false},
		{"a.woff", "font/woff", false},
		{"a.ico", "image/x-icon", false},
		{"a.xml", "application/xml", true},
		{"a.txt", "text/plain; charset=utf-8", true},
		{"a.md", "text/markdown; charset=utf-8", true},
		{"a.bin", "", false},
	} {
		if got := contentType(tc.name); got != tc.ctype {
			t.Errorf("contentType(%q) = %q, want %q", tc.name, got, tc.ctype)
		}
		if got := compressible(tc.ctype); got != tc.compress {
			t.Errorf("compressible(%q) = %v, want %v", tc.ctype, got, tc.compress)
		}
	}
	if !compressible("application/javascript") {
		t.Error("compressible(application/javascript) = false, want true")
	}
}

func TestAcceptsGzipAndIsProbe(t *testing.T) {
	for header, want := range map[string]bool{"": false, "gzip": true, "br, gzip;q=0.5": true, "identity": false} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Accept-Encoding", header)
		if got := acceptsGzip(r); got != want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", header, got, want)
		}
	}
	for path, want := range map[string]bool{"/healthz": true, "/readyz": true, "/healthz/": false, "/": false, "/en/": false} {
		if got := isProbe(path); got != want {
			t.Errorf("isProbe(%q) = %v, want %v", path, got, want)
		}
	}
}

// TestFixtureRouteNames pins routeOf against a book of known contents, and
// that it names the not-found page exactly when serve answers with it.
func TestFixtureRouteNames(t *testing.T) {
	useBook(t, fixtureBook(t))
	checkRoutes(t, []routeCase{
		{"/en/", "/en/"},
		{"/en", "/en/"},
		{"/zh/", "/zh/"},
		{"/en/foundations", "/en/{page}"},
		{"/en/foundations/", "/en/{page}"},
		{"/en/foundations/scaling", "/en/{part}/{chapter}"},
		{"/en/search.json", "/en/search.json"},
		{"/agentweb.json", "/agentweb.json"},
		{"/en/index.md", "/en/index.md"},
		{"/en/foundations/scaling.md", "/en/{part}/{chapter}.md"},
		{"/en/figures/diagram.png", "/{asset}.png"},
		{"/en/foundations/nope.md", unknownRoute},
		{"/en/nope.md", unknownRoute},
		{"/en/foundations/scaling.md.gz", unknownRoute},
		{"/en/search.json.gz", unknownRoute},
		{"/zh/nope", unknownRoute},
		{"/en/foundations/nope/deeper", unknownRoute},
		{"/404", unknownRoute},
		{"/404/", unknownRoute},
	})

	// Pages and twins nested deeper than a part and a chapter share the general
	// templates, so the set of route names stays bounded.
	deep := fixtureBook(t)
	for _, name := range []string{"en/a/b/c.md", "en/a/b/c.html", "en/top.md"} {
		deep[name] = &fstest.MapFile{Data: []byte("x")}
	}
	useBook(t, deep)
	checkRoutes(t, []routeCase{
		{"/en/a/b/c.md", "/en/{path}.md"},
		{"/en/a/b/c", "/en/{path}"},
		{"/en/top.md", "/en/{page}.md"},
	})
}

// TestRouteOfNamesTheRelayAndMatchedPatterns: the relay's subpath is chosen by
// the client, so every signal shares one name; a request the comments mux
// already matched keeps the matched route, with or without a method.
func TestRouteOfNamesTheRelayAndMatchedPatterns(t *testing.T) {
	useBook(t, fixtureBook(t))
	prev := telemetryRelay
	t.Cleanup(func() { telemetryRelay = prev })
	telemetryRelay = http.NotFoundHandler()

	r := httptest.NewRequest(http.MethodPost, "/v1/telemetry/v1/traces", nil)
	if got, want := routeOf(r), telemetryPrefix+"/{signal}"; got != want {
		t.Errorf("routeOf(relay) = %q, want %q", got, want)
	}

	r = httptest.NewRequest(http.MethodGet, "/anything", nil)
	r.Pattern = "/login"
	if got := routeOf(r); got != "/login" {
		t.Errorf("routeOf(pattern without a method) = %q, want /login", got)
	}
}

// failingWriter is a ResponseWriter whose body write always fails, as when the
// client has gone away after the status line.
type failingWriter struct {
	header http.Header
	status int
}

func (f *failingWriter) Header() http.Header       { return f.header }
func (f *failingWriter) WriteHeader(status int)    { f.status = status }
func (f *failingWriter) Write([]byte) (int, error) { return 0, errors.New("client went away") }

// TestNotFoundSurvivesAClosedClient: the status is already sent when the body
// write fails, so the page is dropped without a panic and the status stands.
func TestNotFoundSurvivesAClosedClient(t *testing.T) {
	useBook(t, fixtureBook(t))
	w := &failingWriter{header: http.Header{}}
	serve(w, httptest.NewRequest(http.MethodGet, "/en/nope", nil))
	if w.status != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.status)
	}
}

// closeFailFS hands out files whose Close fails, as a descriptor error would.
type closeFailFS struct{ fs.FS }

type closeFailFile struct{ fs.File }

func (closeFailFile) Close() error { return errors.New("close failed") }

// Seek keeps the file servable by range, as the embedded files are.
func (c closeFailFile) Seek(offset int64, whence int) (int64, error) {
	seeker, ok := c.File.(io.Seeker)
	if !ok {
		return 0, errors.New("file cannot seek")
	}
	return seeker.Seek(offset, whence)
}

func (c closeFailFS) Open(name string) (fs.File, error) {
	f, err := c.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return closeFailFile{f}, nil
}

// TestFailedCloseDoesNotLoseThePage: the response was already written from the
// file, so a close error is logged and the page still counts as served.
func TestFailedCloseDoesNotLoseThePage(t *testing.T) {
	useBook(t, closeFailFS{fixtureBook(t)})
	w := request(serveHandler, "GET", "/en/foundations", nil)
	if w.Code != http.StatusOK || w.Body.String() != "<h1>Foundations</h1>" {
		t.Fatalf("got %d %q, want the page", w.Code, w.Body.String())
	}
}

// agentFixture loads the agent-facing handlers from the fixture book, as run
// does, and returns a server over the full handler.
func agentFixture(t *testing.T) *httptest.Server {
	t.Helper()
	useBook(t, fixtureBook(t))
	docs, pages, err := loadAgentWeb(book)
	if err != nil {
		t.Fatalf("loadAgentWeb: %v", err)
	}
	prevDocs, prevPages := agentDocs, agentPages
	t.Cleanup(func() { agentDocs, agentPages = prevDocs, prevPages })
	agentDocs, agentPages = docs, pages
	srv := httptest.NewServer(newHandler())
	t.Cleanup(srv.Close)
	return srv
}

func TestLoadAgentWebServesTheGeneratedDocuments(t *testing.T) {
	srv := agentFixture(t)
	for _, tc := range []struct {
		path string
		want string
	}{
		{"/robots.txt", "Content-Signal"},
		{"/sitemap.xml", "https://aaai.example/en/foundations/scaling"},
		{"/llms.txt", "# AI as an Infrastructure"},
		{"/zh/llms.txt", "# AI 即基础设施"},
		{"/llms-full.txt", "# Scaling"},
		{"/zh/llms-full.txt", "# 首页"},
	} {
		w := fetchWith(t, srv.URL+tc.path, nil)
		if w.StatusCode != 200 {
			t.Errorf("%s: status %d, want 200", tc.path, w.StatusCode)
			continue
		}
		if body := readAll(t, w); !strings.Contains(body, tc.want) {
			t.Errorf("%s does not contain %q:\n%s", tc.path, tc.want, body)
		}
	}
}

func TestLoadAgentWebNegotiatesMarkdown(t *testing.T) {
	srv := agentFixture(t)

	md := fetchWith(t, srv.URL+"/en/", map[string]string{"Accept": "text/markdown"})
	if got := md.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/markdown") {
		t.Errorf("Content-Type = %q, want the Markdown twin", got)
	}
	if body := readAll(t, md); body != "# Home\n" {
		t.Errorf("body = %q, want the twin", body)
	}

	page := fetchWith(t, srv.URL+"/en/", map[string]string{"Accept": browserAccept})
	if got := page.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("browser Content-Type = %q, want HTML", got)
	}
	links := strings.Join(page.Header.Values("Link"), ", ")
	for _, want := range []string{`</en/index.md>; rel="alternate"; type="text/markdown"`, `</llms.txt>; rel="describedby"`} {
		if !strings.Contains(links, want) {
			t.Errorf("Link = %q, want it to contain %s", links, want)
		}
	}
	if body := readAll(t, page); body != "<h1>Home</h1>" {
		t.Errorf("browser body = %q", body)
	}
}

func fetchWith(t *testing.T, url string, hdr map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("request %s: %v", url, err)
	}
	req.Header.Set("Accept-Encoding", "identity")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	return resp
}

func readAll(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}

func TestLoadAgentWebRefusesAMissingTwin(t *testing.T) {
	tree := fixtureBook(t)
	delete(tree, "en/foundations/scaling.md")
	if _, _, err := loadAgentWeb(tree); err == nil {
		t.Fatal("loadAgentWeb succeeded with a Markdown twin the index names but the build did not write")
	}
}

// TestMainPrintsTheVersion: "aaai-web version" prints the build line and
// returns before any server starts, which is what the image gate runs.
func TestMainPrintsTheVersion(t *testing.T) {
	prevArgs, prevStdout := os.Args, os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Args, os.Stdout = []string{"aaai-web", "version"}, w
	t.Cleanup(func() { os.Args, os.Stdout = prevArgs, prevStdout })

	main()

	os.Stdout = prevStdout
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read pipe: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != versionLine() {
		t.Fatalf("main() printed %q, want %q", got, versionLine())
	}
}

// preserveGlobals restores what run sets for the process, and the logger the
// telemetry bootstrap replaces.
func preserveGlobals(t *testing.T) {
	t.Helper()
	prevDocs, prevPages, prevAPI, prevRelay, prevPing := agentDocs, agentPages, commentsAPI, telemetryRelay, dbPing
	t.Cleanup(func() {
		agentDocs, agentPages, commentsAPI, telemetryRelay, dbPing = prevDocs, prevPages, prevAPI, prevRelay, prevPing
	})
}

func clearServerEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"DATABASE_URL", "DATABASE_POOL_URL", "LISTEN_ADDR", "PORT", "OTEL_EXPORTER_OTLP_ENDPOINT"} {
		t.Setenv(k, "")
	}
}

func TestRunRefusesToStartWithoutAPageIndex(t *testing.T) {
	preserveGlobals(t)
	clearServerEnv(t)
	useBook(t, fstest.MapFS{".gitkeep": {}})

	err := run()
	if err == nil || !strings.Contains(err.Error(), "agentweb:") {
		t.Fatalf("run() = %v, want an agentweb startup error", err)
	}
}

func TestRunRefusesAnUnusableDatabaseURL(t *testing.T) {
	preserveGlobals(t)
	clearServerEnv(t)
	useBook(t, fixtureBook(t))
	t.Setenv("DATABASE_URL", "://not-a-dsn")

	err := run()
	if err == nil || !strings.Contains(err.Error(), "database:") {
		t.Fatalf("run() = %v, want a database startup error", err)
	}
	if commentsAPI != nil {
		t.Error("the comments API was mounted over a database that did not open")
	}
}

// TestRunReportsAListenFailure: with no database the server is the static book
// plus the relay, and a listen address that is taken ends the process with the
// bind error instead of hanging.
func TestRunReportsAListenFailure(t *testing.T) {
	preserveGlobals(t)
	clearServerEnv(t)
	useBook(t, fixtureBook(t))

	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() {
		if err := taken.Close(); err != nil {
			t.Errorf("close listener: %v", err)
		}
	})
	t.Setenv("LISTEN_ADDR", taken.Addr().String())

	done := make(chan error, 1)
	go func() { done <- run() }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("run() = nil on a taken address, want the bind error")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("run() did not return on a taken address")
	}
	if commentsAPI != nil || dbPing != nil {
		t.Error("run mounted comments with no database configured")
	}
	if agentDocs["/robots.txt"] == nil || telemetryRelay == nil {
		t.Error("run did not install the agent-facing documents and the telemetry relay")
	}
}
