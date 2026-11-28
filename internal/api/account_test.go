// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/latere-ai/ai-as-an-infrastructure/internal/api"
	"github.com/latere-ai/ai-as-an-infrastructure/internal/store"
)

// signedInOnly lists the account reads that answer 401 to an anonymous caller.
var signedInOnly = []string{"/api/bookmarks", "/api/me/comments", "/api/me/notes"}

func TestAccountReadsRequireLogin(t *testing.T) {
	h := api.New(newProgStore(), api.Anonymous{}, nil)
	for _, target := range signedInOnly {
		w := do(h, "GET", target, "")
		wantStatus(t, w, http.StatusUnauthorized)
		if errorOf(t, w) != "login required" {
			t.Errorf("GET %s error = %q", target, errorOf(t, w))
		}
	}
}

// TestAccountListsAreArraysNotNull: a reader with nothing saved gets [], which
// the page can iterate, never null.
func TestAccountListsAreArraysNotNull(t *testing.T) {
	h := api.New(newProgStore(), reader, nil)
	for _, target := range append([]string{"/api/notes?lang=en&path=p"}, signedInOnly...) {
		w := do(h, "GET", target, "")
		wantStatus(t, w, http.StatusOK)
		if got := strings.TrimSpace(w.Body.String()); got != "[]" {
			t.Errorf("GET %s = %s, want []", target, got)
		}
	}
}

func TestAccountReadsReturnTheStoredRows(t *testing.T) {
	ps := newProgStore()
	when := time.Date(2026, 11, 5, 7, 0, 0, 0, time.UTC)
	ps.bookmarks = []store.PageRef{{Lang: "en", Path: "a", CreatedAt: when}}
	ps.mine = []*store.Comment{{ID: "c1", Lang: "en", Path: "a", BodyMD: "mine", Mine: true}}
	ps.notes = []*store.Note{{ID: "n1", Lang: "en", Path: "a", BodyMD: "private"}}
	h := api.New(ps, reader, nil)

	if got := decodeBody[[]store.PageRef](t, do(h, "GET", "/api/bookmarks", "")); len(got) != 1 || got[0].Path != "a" || !got[0].CreatedAt.Equal(when) {
		t.Errorf("bookmarks = %+v", got)
	}
	if got := decodeBody[[]store.Comment](t, do(h, "GET", "/api/me/comments", "")); len(got) != 1 || got[0].ID != "c1" {
		t.Errorf("my comments = %+v", got)
	}
	for _, target := range []string{"/api/me/notes", "/api/notes?lang=en&path=a"} {
		if got := decodeBody[[]store.Note](t, do(h, "GET", target, "")); len(got) != 1 || got[0].ID != "n1" {
			t.Errorf("GET %s = %+v", target, got)
		}
	}
}

func TestAccountReadsReportStoreFailures(t *testing.T) {
	for _, tc := range []struct{ op, target string }{
		{"ListBookmarks", "/api/bookmarks"},
		{"ListByAuthor", "/api/me/comments"},
		{"ListAllNotes", "/api/me/notes"},
		{"ListNotes", "/api/notes?lang=en&path=p"},
	} {
		ps := newProgStore()
		ps.fail(tc.op)
		w := do(api.New(ps, reader, nil), "GET", tc.target, "")
		wantStatus(t, w, http.StatusInternalServerError)
		if errorOf(t, w) != "list failed" {
			t.Errorf("GET %s error = %q, want list failed", tc.target, errorOf(t, w))
		}
	}
}

func TestListNotesAnonymousIsEmptyNotAnError(t *testing.T) {
	w := do(api.New(newProgStore(), api.Anonymous{}, nil), "GET", "/api/notes?lang=en&path=p", "")
	wantStatus(t, w, http.StatusOK)
	if got := strings.TrimSpace(w.Body.String()); got != "[]" {
		t.Errorf("body = %s, want []", got)
	}
	wantStatus(t, do(api.New(newProgStore(), reader, nil), "GET", "/api/notes?lang=fr&path=p", ""), http.StatusBadRequest)
}

func TestToggleBookmark(t *testing.T) {
	put := func(h *api.Handler, body string) *httptest.ResponseRecorder {
		return do(h, "PUT", "/api/bookmark", body)
	}

	for _, on := range []bool{true, false} {
		ps := newProgStore()
		ps.toggled = on
		w := put(api.New(ps, reader, nil), `{"lang":"zh","path":"reasoning/x"}`)
		wantStatus(t, w, http.StatusOK)
		if got := decodeBody[map[string]bool](t, w); got["bookmarked"] != on {
			t.Errorf("response = %v, want bookmarked=%v", got, on)
		}
		if ps.bookmarkArg != [3]string{"u1", "zh", "reasoning/x"} {
			t.Errorf("store saw %v", ps.bookmarkArg)
		}
	}

	wantStatus(t, put(api.New(newProgStore(), api.Anonymous{}, nil), `{"lang":"en","path":"p"}`), http.StatusUnauthorized)
	wantStatus(t, put(api.New(newProgStore(), noCSRF, nil), `{"lang":"en","path":"p"}`), http.StatusForbidden)
	wantStatus(t, put(api.New(newProgStore(), reader, nil), `{"lang":"fr","path":"p"}`), http.StatusBadRequest)
	// A body that does not decode is answered once, with the decoder's message.
	unknown := put(api.New(newProgStore(), reader, nil), `{"lang":"en","nope":"p"}`)
	wantStatus(t, unknown, http.StatusBadRequest)
	if errorOf(t, unknown) != "bad json" {
		t.Errorf("error = %q, want bad json", errorOf(t, unknown))
	}

	ps := newProgStore()
	ps.fail("ToggleBookmark")
	w := put(api.New(ps, reader, nil), `{"lang":"en","path":"p"}`)
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "bookmark failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func TestCreateNote(t *testing.T) {
	post := func(h *api.Handler, body string) *httptest.ResponseRecorder {
		return do(h, "POST", "/api/notes", body)
	}

	ps := newProgStore()
	w := post(api.New(ps, reader, nil), `{"lang":"en","path":"p","body":"  remember  ",
		"anchor":{"exact":"q","prefix":"","suffix":"","section":"s"}}`)
	wantStatus(t, w, http.StatusCreated)
	n := ps.createdNote
	if n == nil || n.BodyMD != "remember" || n.Lang != "en" || n.Path != "p" || n.Anchor == nil || n.Anchor.Exact != "q" {
		t.Fatalf("stored note = %+v", n)
	}
	if ps.noteOwner != "u1" {
		t.Errorf("note owner = %q, want u1", ps.noteOwner)
	}
	if got := decodeBody[store.Note](t, w); got.ID != "note-1" {
		t.Errorf("response id = %q", got.ID)
	}

	wantStatus(t, post(api.New(newProgStore(), api.Anonymous{}, nil), `{"lang":"en","path":"p","body":"x"}`), http.StatusUnauthorized)
	wantStatus(t, post(api.New(newProgStore(), noCSRF, nil), `{"lang":"en","path":"p","body":"x"}`), http.StatusForbidden)
	wantStatus(t, post(api.New(newProgStore(), reader, nil), `{"lang":"fr","path":"p","body":"x"}`), http.StatusBadRequest)
	unknown := post(api.New(newProgStore(), reader, nil), `{"lang":"en","path":"p","body":"x","extra":1}`)
	wantStatus(t, unknown, http.StatusBadRequest)
	if errorOf(t, unknown) != "bad json" {
		t.Errorf("error = %q, want bad json", errorOf(t, unknown))
	}

	empty := post(api.New(newProgStore(), reader, nil), `{"lang":"en","path":"p","body":" "}`)
	wantStatus(t, empty, http.StatusBadRequest)
	if errorOf(t, empty) != "body empty or too long" {
		t.Errorf("error = %q", errorOf(t, empty))
	}
	tooLong := `{"lang":"en","path":"p","body":"` + strings.Repeat("x", 10001) + `"}`
	wantStatus(t, post(api.New(newProgStore(), reader, nil), tooLong), http.StatusBadRequest)

	failing := newProgStore()
	failing.fail("CreateNote")
	w = post(api.New(failing, reader, nil), `{"lang":"en","path":"p","body":"x"}`)
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "note failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func TestDeleteNote(t *testing.T) {
	del := func(h *api.Handler) *httptest.ResponseRecorder { return do(h, "DELETE", "/api/notes/n1", "") }

	wantStatus(t, del(api.New(newProgStore(), reader, nil)), http.StatusNoContent)
	wantStatus(t, del(api.New(newProgStore(), api.Anonymous{}, nil)), http.StatusUnauthorized)
	wantStatus(t, del(api.New(newProgStore(), noCSRF, nil)), http.StatusForbidden)

	missing := newProgStore()
	missing.errs["DeleteNote"] = store.ErrNotFound
	wantStatus(t, del(api.New(missing, reader, nil)), http.StatusNotFound)

	broken := newProgStore()
	broken.fail("DeleteNote")
	w := del(api.New(broken, reader, nil))
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "delete failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func TestStats(t *testing.T) {
	ps := newProgStore()
	ps.stats = store.Stats{Views: 9, Visitors: 4}
	h := api.New(ps, api.Anonymous{}, nil)

	w := do(h, "GET", "/api/stats?lang=en&path=p", "")
	wantStatus(t, w, http.StatusOK)
	if got := decodeBody[store.Stats](t, w); got != ps.stats {
		t.Errorf("stats = %+v, want %+v", got, ps.stats)
	}
	wantStatus(t, do(h, "GET", "/api/stats?lang=&path=p", ""), http.StatusBadRequest)

	ps.fail("PageStats")
	w = do(h, "GET", "/api/stats?lang=en&path=p", "")
	wantStatus(t, w, http.StatusInternalServerError)
	if errorOf(t, w) != "stats failed" {
		t.Errorf("error = %q", errorOf(t, w))
	}
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// TestRecordViewVisitorIdentity covers how a view is attributed: a signed-in
// reader by subject, an anonymous one by a persistent cookie that is issued
// once and then reused so unique visitors are not inflated.
func TestRecordViewVisitorIdentity(t *testing.T) {
	const body = `{"lang":"en","path":"p"}`

	t.Run("signed in", func(t *testing.T) {
		ps := newProgStore()
		ps.stats = store.Stats{Views: 3, Visitors: 2}
		w := do(api.New(ps, reader, nil), "POST", "/api/view", body)
		wantStatus(t, w, http.StatusOK)
		if ps.viewVisitor != "u:u1" {
			t.Errorf("visitor = %q, want u:u1", ps.viewVisitor)
		}
		if cookieNamed(w, "aaai-vid") != nil {
			t.Error("a signed-in reader was given an anonymous visitor cookie")
		}
		if got := decodeBody[store.Stats](t, w); got != ps.stats {
			t.Errorf("response = %+v, want the page stats %+v", got, ps.stats)
		}
	})

	t.Run("anonymous gets a cookie", func(t *testing.T) {
		ps := newProgStore()
		w := do(api.New(ps, api.Anonymous{}, nil), "POST", "/api/view", body)
		wantStatus(t, w, http.StatusOK)
		c := cookieNamed(w, "aaai-vid")
		if c == nil || len(c.Value) != 32 {
			t.Fatalf("cookie = %+v, want a 32-character visitor id", c)
		}
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Secure || c.MaxAge != 86400*365 || c.Path != "/" {
			t.Errorf("cookie attributes = %+v", c)
		}
		if ps.viewVisitor != "v:"+c.Value {
			t.Errorf("visitor = %q, want v:%s", ps.viewVisitor, c.Value)
		}
	})

	t.Run("secure behind https", func(t *testing.T) {
		r := httptest.NewRequest("POST", "/api/view", strings.NewReader(body))
		r.Header.Set("X-Forwarded-Proto", "https")
		w := httptest.NewRecorder()
		api.New(newProgStore(), api.Anonymous{}, nil).ServeHTTP(w, r)
		if c := cookieNamed(w, "aaai-vid"); c == nil || !c.Secure {
			t.Errorf("cookie = %+v, want Secure over https", c)
		}
	})

	t.Run("returning visitor keeps the cookie", func(t *testing.T) {
		ps := newProgStore()
		r := httptest.NewRequest("POST", "/api/view", strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "aaai-vid", Value: "abc"})
		w := httptest.NewRecorder()
		api.New(ps, api.Anonymous{}, nil).ServeHTTP(w, r)
		if ps.viewVisitor != "v:abc" {
			t.Errorf("visitor = %q, want v:abc", ps.viewVisitor)
		}
		if cookieNamed(w, "aaai-vid") != nil {
			t.Error("a new cookie was issued to a returning visitor")
		}
	})

	t.Run("stats read failure still answers", func(t *testing.T) {
		ps := newProgStore()
		ps.fail("PageStats")
		w := do(api.New(ps, api.Anonymous{}, nil), "POST", "/api/view", body)
		wantStatus(t, w, http.StatusOK)
		if got := decodeBody[store.Stats](t, w); got != (store.Stats{}) {
			t.Errorf("stats = %+v, want zero when they cannot be read", got)
		}
	})

	t.Run("rejections", func(t *testing.T) {
		h := api.New(newProgStore(), api.Anonymous{}, nil)
		wantStatus(t, do(h, "POST", "/api/view", `{"lang":"fr","path":"p"}`), http.StatusBadRequest)
		wantStatus(t, do(h, "POST", "/api/view", `{"lang":"en","bogus":1}`), http.StatusBadRequest)

		ps := newProgStore()
		ps.fail("RecordView")
		w := do(api.New(ps, api.Anonymous{}, nil), "POST", "/api/view", body)
		wantStatus(t, w, http.StatusInternalServerError)
		if errorOf(t, w) != "view failed" {
			t.Errorf("error = %q", errorOf(t, w))
		}
	})
}
