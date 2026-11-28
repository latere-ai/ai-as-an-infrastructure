// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package api_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/latere-ai/ai-as-an-infrastructure/internal/api"
	"github.com/latere-ai/ai-as-an-infrastructure/internal/store"
)

var errStore = errors.New("store unavailable")

// progStore is a commentStore the test scripts: each method fails when its
// name is in errs, returns the configured value otherwise, and records what the
// handler passed so a test can assert the arguments, not only the response.
type progStore struct {
	*fakeStore
	errs map[string]error

	recent    int
	bookmarks []store.PageRef
	mine      []*store.Comment
	notes     []*store.Note
	stats     store.Stats
	toggled   bool

	listViewer  string
	created     *store.Comment
	createdNote *store.Note
	noteOwner   string
	viewVisitor string
	reaction    [3]string
	bookmarkArg [3]string
}

func newProgStore() *progStore {
	return &progStore{fakeStore: newFakeStore(), errs: map[string]error{}, toggled: true}
}

func (p *progStore) fail(op string) { p.errs[op] = errStore }

func (p *progStore) ListByPage(ctx context.Context, lang, path, viewer string) ([]*store.Comment, error) {
	p.listViewer = viewer
	if err := p.errs["ListByPage"]; err != nil {
		return nil, err
	}
	return p.fakeStore.ListByPage(ctx, lang, path, viewer)
}

func (p *progStore) Create(ctx context.Context, c *store.Comment) (*store.Comment, error) {
	if err := p.errs["Create"]; err != nil {
		return nil, err
	}
	p.created = c
	return p.fakeStore.Create(ctx, c)
}

func (p *progStore) GetByID(ctx context.Context, id string) (*store.Comment, error) {
	if err := p.errs["GetByID"]; err != nil {
		return nil, err
	}
	return p.fakeStore.GetByID(ctx, id)
}

func (p *progStore) UpdateBody(ctx context.Context, id, body string) error {
	if err := p.errs["UpdateBody"]; err != nil {
		return err
	}
	return p.fakeStore.UpdateBody(ctx, id, body)
}

func (p *progStore) SoftDelete(ctx context.Context, id string) error {
	if err := p.errs["SoftDelete"]; err != nil {
		return err
	}
	return p.fakeStore.SoftDelete(ctx, id)
}

func (p *progStore) ToggleReaction(_ context.Context, id, sub, emoji string) (bool, error) {
	p.reaction = [3]string{id, sub, emoji}
	if err := p.errs["ToggleReaction"]; err != nil {
		return false, err
	}
	return p.toggled, nil
}

func (p *progStore) CountRecentByAuthor(context.Context, string, time.Time) (int, error) {
	if err := p.errs["CountRecentByAuthor"]; err != nil {
		return 0, err
	}
	return p.recent, nil
}

func (p *progStore) ToggleBookmark(_ context.Context, sub, lang, path string) (bool, error) {
	p.bookmarkArg = [3]string{sub, lang, path}
	if err := p.errs["ToggleBookmark"]; err != nil {
		return false, err
	}
	return p.toggled, nil
}

func (p *progStore) ListBookmarks(context.Context, string) ([]store.PageRef, error) {
	return p.bookmarks, p.errs["ListBookmarks"]
}

func (p *progStore) ListByAuthor(context.Context, string) ([]*store.Comment, error) {
	return p.mine, p.errs["ListByAuthor"]
}

func (p *progStore) CreateNote(_ context.Context, n *store.Note, sub string) (*store.Note, error) {
	if err := p.errs["CreateNote"]; err != nil {
		return nil, err
	}
	p.createdNote, p.noteOwner = n, sub
	n.ID = "note-1"
	return n, nil
}

func (p *progStore) ListNotes(context.Context, string, string, string) ([]*store.Note, error) {
	return p.notes, p.errs["ListNotes"]
}

func (p *progStore) ListAllNotes(context.Context, string) ([]*store.Note, error) {
	return p.notes, p.errs["ListAllNotes"]
}

func (p *progStore) DeleteNote(context.Context, string, string) error { return p.errs["DeleteNote"] }

func (p *progStore) RecordView(_ context.Context, _, _, visitor string) error {
	p.viewVisitor = visitor
	return p.errs["RecordView"]
}

func (p *progStore) PageStats(context.Context, string, string) (store.Stats, error) {
	return p.stats, p.errs["PageStats"]
}

var (
	reader   = fakeID{user: &api.User{Sub: "u1", Name: "Ada", Avatar: "av.png"}, csrf: true}
	noCSRF   = fakeID{user: &api.User{Sub: "u1", Name: "Ada"}, csrf: false}
	platform = fakeID{user: &api.User{Sub: "root", Roles: []string{api.RolePlatformAdmin}}, csrf: true}
)

func decodeBody[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", w.Body.String(), err)
	}
	return v
}

func errorOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	return decodeBody[map[string]string](t, w)["error"]
}

func wantStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d (%s), want %d", w.Code, strings.TrimSpace(w.Body.String()), status)
	}
}

func TestUserHasIsNilSafe(t *testing.T) {
	var none *api.User
	if none.Has(api.RolePlatformAdmin) {
		t.Fatal("a nil user holds a role")
	}
	if (&api.User{Roles: []string{"member"}}).Has(api.RolePlatformAdmin) {
		t.Fatal("a member holds platform_admin")
	}
}

// TestAnonymousIdentityRejectsEverything: with no auth configured the identity
// issues no token and approves no write.
func TestAnonymousIdentityRejectsEverything(t *testing.T) {
	var id api.Anonymous
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	if id.User(httptest.NewRecorder(), r) != nil {
		t.Error("Anonymous.User returned a user")
	}
	if tok := id.EnsureCSRF(httptest.NewRecorder(), r); tok != "" {
		t.Errorf("Anonymous.EnsureCSRF = %q, want empty", tok)
	}
	if id.CheckCSRF(r) {
		t.Error("Anonymous.CheckCSRF approved a request")
	}
}

func TestMeSignedInReturnsProfileAndToken(t *testing.T) {
	w := do(api.New(newProgStore(), reader, nil), "GET", "/api/me", "")
	wantStatus(t, w, http.StatusOK)
	got := decodeBody[map[string]any](t, w)
	want := map[string]any{"sub": "u1", "name": "Ada", "avatar": "av.png", "admin": false, "csrf": "tok"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("/api/me %s = %v, want %v", k, got[k], v)
		}
	}
}

func TestOwnsAndRoute(t *testing.T) {
	noop := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	routes := &api.AuthRoutes{Login: noop, Callback: noop, Logout: noop, LogoutNotify: noop}
	open := api.New(newProgStore(), api.Anonymous{}, nil)
	withLogin := api.New(newProgStore(), api.Anonymous{}, routes)

	for _, tc := range []struct {
		path      string
		open, log bool
	}{
		{"/api/comments", true, true},
		{"/api/anything/else", true, true},
		{"/login", false, true},
		{"/callback", false, true},
		{"/logout", false, true},
		{"/logout/notify", false, true},
		{"/logout/other", false, false},
		{"/en/index", false, false},
		{"/apix", false, false},
	} {
		if got := open.Owns(tc.path); got != tc.open {
			t.Errorf("without login Owns(%q) = %v, want %v", tc.path, got, tc.open)
		}
		if got := withLogin.Owns(tc.path); got != tc.log {
			t.Errorf("with login Owns(%q) = %v, want %v", tc.path, got, tc.log)
		}
	}

	// The login routes are served by the handlers the caller passed.
	if w := do(withLogin, "GET", "/callback", ""); w.Code != http.StatusTeapot {
		t.Errorf("GET /callback = %d, want the supplied handler's %d", w.Code, http.StatusTeapot)
	}
	if w := do(open, "GET", "/callback", ""); w.Code != http.StatusNotFound {
		t.Errorf("GET /callback without login = %d, want 404", w.Code)
	}

	for _, tc := range []struct{ method, path, want string }{
		{"GET", "/api/comments", "/api/comments"},
		{"PATCH", "/api/comments/abc", "/api/comments/{id}"},
		{"PUT", "/api/comments/abc/reactions/x", "/api/comments/{id}/reactions/{emoji}"},
		{"DELETE", "/api/notes/n1", "/api/notes/{id}"},
		{"GET", "/api/nothing", ""},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		if got := withLogin.Route(r); got != tc.want {
			t.Errorf("Route(%s %s) = %q, want %q", tc.method, tc.path, got, tc.want)
		}
	}
}

func TestListPassesViewerAndRejectsBadLang(t *testing.T) {
	ps := newProgStore()
	h := api.New(ps, reader, nil)

	wantStatus(t, do(h, "GET", "/api/comments?lang=fr&path=p", ""), http.StatusBadRequest)

	w := do(h, "GET", "/api/comments?lang=zh&path=p", "")
	wantStatus(t, w, http.StatusOK)
	if ps.listViewer != "u1" {
		t.Errorf("store saw viewer %q, want u1", ps.listViewer)
	}
	if body := strings.TrimSpace(w.Body.String()); body != "[]" {
		t.Errorf("an empty page = %s, want []", body)
	}

	anon := newProgStore()
	do(api.New(anon, api.Anonymous{}, nil), "GET", "/api/comments?lang=en&path=p", "")
	if anon.listViewer != "" {
		t.Errorf("anonymous viewer = %q, want empty", anon.listViewer)
	}

	ps.fail("ListByPage")
	w = do(h, "GET", "/api/comments?lang=en&path=p", "")
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "list failed" || strings.Contains(w.Body.String(), errStore.Error()) {
		t.Errorf("body = %s, want a generic message that does not leak the store error", w.Body)
	}
}

func TestCreateValidation(t *testing.T) {
	long := strings.Repeat("x", 10001)
	for _, tc := range []struct {
		name string
		body string
		want int
		msg  string
	}{
		{"unknown member", `{"lang":"en","path":"p","body":"hi","extra":1}`, 400, "bad json"},
		{"not json", `nope`, 400, "bad json"},
		{"bad lang", `{"lang":"de","path":"p","body":"hi"}`, 400, "bad lang"},
		{"empty body", `{"lang":"en","path":"p","body":"   "}`, 400, "body empty or too long"},
		{"too long", `{"lang":"en","path":"p","body":"` + long + `"}`, 400, "body empty or too long"},
		{"limit counts runes not bytes", `{"lang":"zh","path":"p","body":"` + strings.Repeat("中", 10000) + `"}`, 201, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := do(api.New(newProgStore(), reader, nil), "POST", "/api/comments", tc.body)
			wantStatus(t, w, tc.want)
			if tc.msg != "" && errorOf(t, w) != tc.msg {
				t.Errorf("error = %q, want %q", errorOf(t, w), tc.msg)
			}
		})
	}
}

func TestCreateStoresTrimmedBodyWithAuthorAndAnchor(t *testing.T) {
	ps := newProgStore()
	body := `{"lang":"en","path":"reasoning/x","body":"  hello  ",
		"anchor":{"exact":"quote","prefix":"` + strings.Repeat("p", 300) + `","suffix":"s","section":"sec"}}`
	w := do(api.New(ps, reader, nil), "POST", "/api/comments", body)
	wantStatus(t, w, http.StatusCreated)

	c := ps.created
	if c == nil {
		t.Fatal("nothing reached the store")
	}
	if c.BodyMD != "hello" || c.AuthorSub != "u1" || c.AuthorName != "Ada" || c.AuthorAvatar != "av.png" {
		t.Errorf("stored %+v, want trimmed body and the signed-in author", c)
	}
	if c.Anchor == nil || c.Anchor.Exact != "quote" || len(c.Anchor.Prefix) != 200 || c.Anchor.Section != "sec" {
		t.Errorf("anchor = %+v, want the quote with its prefix clipped to 200", c.Anchor)
	}
	if got := decodeBody[store.Comment](t, w); got.ID != "id1" {
		t.Errorf("response id = %q, want the stored comment", got.ID)
	}
}

func TestCreateDropsAnchorWithoutAQuote(t *testing.T) {
	ps := newProgStore()
	do(api.New(ps, reader, nil), "POST", "/api/comments",
		`{"lang":"en","path":"p","body":"hi","anchor":{"exact":"  ","prefix":"a"}}`)
	if ps.created == nil || ps.created.Anchor != nil {
		t.Fatalf("stored %+v, want the blank-quote anchor dropped", ps.created)
	}
}

func TestCreateParentRules(t *testing.T) {
	setup := func() *progStore {
		ps := newProgStore()
		ps.byID["top"] = &store.Comment{ID: "top", Lang: "en", Path: "p"}
		ps.byID["reply"] = &store.Comment{ID: "reply", Lang: "en", Path: "p", ParentID: new("top")}
		ps.byID["elsewhere"] = &store.Comment{ID: "elsewhere", Lang: "en", Path: "q"}
		ps.byID["zh-top"] = &store.Comment{ID: "zh-top", Lang: "zh", Path: "p"}
		return ps
	}
	post := func(ps *progStore, parent string) *httptest.ResponseRecorder {
		return do(api.New(ps, reader, nil), "POST", "/api/comments",
			`{"lang":"en","path":"p","body":"hi","parentId":"`+parent+`"}`)
	}

	for _, tc := range []struct {
		name, parent string
		want         int
	}{
		{"top-level parent", "top", http.StatusCreated},
		{"missing parent", "ghost", http.StatusBadRequest},
		{"parent is itself a reply", "reply", http.StatusBadRequest},
		{"parent on another page", "elsewhere", http.StatusBadRequest},
		{"parent in another language", "zh-top", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ps := setup()
			wantStatus(t, post(ps, tc.parent), tc.want)
			if tc.want == http.StatusBadRequest && ps.created != nil {
				t.Error("a comment was stored under an invalid parent")
			}
		})
	}

	ps := setup()
	ps.fail("GetByID")
	w := post(ps, "top")
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "parent lookup failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func TestCreateRateLimit(t *testing.T) {
	body := `{"lang":"en","path":"p","body":"hi"}`
	for _, tc := range []struct {
		recent int
		want   int
	}{{19, 201}, {20, 429}, {500, 429}} {
		ps := newProgStore()
		ps.recent = tc.recent
		w := do(api.New(ps, reader, nil), "POST", "/api/comments", body)
		wantStatus(t, w, tc.want)
		if tc.want == 429 && ps.created != nil {
			t.Errorf("recent=%d: a rate-limited comment was stored", tc.recent)
		}
	}

	// When the count cannot be read the reader is not locked out.
	ps := newProgStore()
	ps.fail("CountRecentByAuthor")
	wantStatus(t, do(api.New(ps, reader, nil), "POST", "/api/comments", body), http.StatusCreated)
}

func TestCreateStoreFailure(t *testing.T) {
	ps := newProgStore()
	ps.fail("Create")
	w := do(api.New(ps, reader, nil), "POST", "/api/comments", `{"lang":"en","path":"p","body":"hi"}`)
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "create failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func TestUpdate(t *testing.T) {
	seed := func() *progStore {
		ps := newProgStore()
		ps.byID["c1"] = &store.Comment{ID: "c1", Lang: "en", Path: "p", AuthorSub: "u1", BodyMD: "old"}
		return ps
	}
	patch := func(h *api.Handler, id, body string) *httptest.ResponseRecorder {
		return do(h, "PATCH", "/api/comments/"+id, body)
	}

	t.Run("author edits", func(t *testing.T) {
		ps := seed()
		w := patch(api.New(ps, reader, nil), "c1", `{"body":"  new text "}`)
		wantStatus(t, w, http.StatusOK)
		if got := decodeBody[store.Comment](t, w); got.BodyMD != "new text" {
			t.Errorf("response body = %q, want the trimmed text", got.BodyMD)
		}
		if ps.byID["c1"].BodyMD != "new text" {
			t.Errorf("stored body = %q", ps.byID["c1"].BodyMD)
		}
	})

	t.Run("anonymous", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), api.Anonymous{}, nil), "c1", `{"body":"x"}`), http.StatusUnauthorized)
	})
	t.Run("missing csrf", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), noCSRF, nil), "c1", `{"body":"x"}`), http.StatusForbidden)
	})
	t.Run("someone else's comment", func(t *testing.T) {
		other := fakeID{user: &api.User{Sub: "u2"}, csrf: true}
		ps := seed()
		wantStatus(t, patch(api.New(ps, other, nil), "c1", `{"body":"x"}`), http.StatusForbidden)
		if ps.byID["c1"].BodyMD != "old" {
			t.Error("a non-author changed the comment")
		}
	})
	t.Run("platform admin may not edit another's words", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), platform, nil), "c1", `{"body":"x"}`), http.StatusForbidden)
	})
	t.Run("not found", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), reader, nil), "ghost", `{"body":"x"}`), http.StatusNotFound)
	})
	t.Run("lookup error", func(t *testing.T) {
		ps := seed()
		ps.fail("GetByID")
		wantStatus(t, patch(api.New(ps, reader, nil), "c1", `{"body":"x"}`), http.StatusInternalServerError)
	})
	t.Run("bad json", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), reader, nil), "c1", `{"body":"x","extra":true}`), http.StatusBadRequest)
	})
	t.Run("empty body", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), reader, nil), "c1", `{"body":" "}`), http.StatusBadRequest)
	})
	t.Run("too long", func(t *testing.T) {
		wantStatus(t, patch(api.New(seed(), reader, nil), "c1", `{"body":"`+strings.Repeat("x", 10001)+`"}`), http.StatusBadRequest)
	})
	t.Run("update error", func(t *testing.T) {
		ps := seed()
		ps.fail("UpdateBody")
		w := patch(api.New(ps, reader, nil), "c1", `{"body":"x"}`)
		wantStatus(t, w, http.StatusInternalServerError)
		if errorOf(t, w) != "update failed" {
			t.Errorf("error = %q", errorOf(t, w))
		}
	})
}

func TestDelete(t *testing.T) {
	seed := func() *progStore {
		ps := newProgStore()
		ps.byID["c1"] = &store.Comment{ID: "c1", AuthorSub: "u1"}
		return ps
	}

	t.Run("author deletes", func(t *testing.T) {
		ps := seed()
		wantStatus(t, do(api.New(ps, reader, nil), "DELETE", "/api/comments/c1", ""), http.StatusNoContent)
		if _, ok := ps.byID["c1"]; ok {
			t.Error("comment still stored")
		}
	})
	t.Run("anonymous", func(t *testing.T) {
		wantStatus(t, do(api.New(seed(), api.Anonymous{}, nil), "DELETE", "/api/comments/c1", ""), http.StatusUnauthorized)
	})
	t.Run("missing csrf", func(t *testing.T) {
		wantStatus(t, do(api.New(seed(), noCSRF, nil), "DELETE", "/api/comments/c1", ""), http.StatusForbidden)
	})
	t.Run("not found", func(t *testing.T) {
		wantStatus(t, do(api.New(seed(), reader, nil), "DELETE", "/api/comments/ghost", ""), http.StatusNotFound)
	})
	t.Run("lookup error", func(t *testing.T) {
		ps := seed()
		ps.fail("GetByID")
		wantStatus(t, do(api.New(ps, reader, nil), "DELETE", "/api/comments/c1", ""), http.StatusInternalServerError)
	})
	t.Run("delete error", func(t *testing.T) {
		ps := seed()
		ps.fail("SoftDelete")
		w := do(api.New(ps, reader, nil), "DELETE", "/api/comments/c1", "")
		wantStatus(t, w, http.StatusInternalServerError)
		if errorOf(t, w) != "delete failed" {
			t.Errorf("error = %q", errorOf(t, w))
		}
	})
}

func TestReact(t *testing.T) {
	for _, added := range []bool{true, false} {
		ps := newProgStore()
		ps.toggled = added
		w := do(api.New(ps, reader, nil), "PUT", "/api/comments/c9/reactions/🚀", "")
		wantStatus(t, w, http.StatusOK)
		got := decodeBody[map[string]any](t, w)
		if got["emoji"] != "🚀" || got["added"] != added {
			t.Errorf("response = %v, want emoji 🚀 added=%v", got, added)
		}
		if ps.reaction != [3]string{"c9", "u1", "🚀"} {
			t.Errorf("store saw %v, want comment c9 by u1 with 🚀", ps.reaction)
		}
	}

	ps := newProgStore()
	ps.fail("ToggleReaction")
	w := do(api.New(ps, reader, nil), "PUT", "/api/comments/c9/reactions/🚀", "")
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "react failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
	wantStatus(t, do(api.New(newProgStore(), api.Anonymous{}, nil), "PUT", "/api/comments/c9/reactions/🚀", ""), http.StatusUnauthorized)
	wantStatus(t, do(api.New(newProgStore(), noCSRF, nil), "PUT", "/api/comments/c9/reactions/🚀", ""), http.StatusForbidden)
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

// TestFailedBodyWriteIsLogged: once the status is sent a failed write cannot
// become an error response, so it must be logged instead of dropped.
func TestFailedBodyWriteIsLogged(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	w := &failingWriter{header: http.Header{}}
	api.New(newProgStore(), api.Anonymous{}, nil).ServeHTTP(w, httptest.NewRequest("GET", "/api/comments?lang=xx", nil))

	if w.status != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.status)
	}
	if out := logs.String(); !strings.Contains(out, "writing a response") || !strings.Contains(out, "client went away") {
		t.Errorf("log = %q, want the failed write recorded with its cause", out)
	}
}
