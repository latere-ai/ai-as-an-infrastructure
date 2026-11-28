// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: MIT

package authn_test

import (
	"encoding/base64"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"latere.ai/x/pkg/authkit"
	"latere.ai/x/pkg/authkit/oidc"

	"github.com/latere-ai/ai-as-an-infrastructure/internal/authn"
)

// unsignedJWT builds an access token the session cookie can carry. The client
// only decodes its payload to learn who the token is for; the issuer's
// signature is checked elsewhere, so none is needed here.
func unsignedJWT(t *testing.T, sub string) string {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"sub": sub})
	if err != nil {
		t.Fatalf("encode claims: %v", err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"none"}`)) + "." + enc(payload) + "."
}

// sessionClient returns a configured OIDC client whose /userinfo endpoint is a
// test server answering with info and status, and a request already carrying a
// session cookie for sub.
func sessionClient(t *testing.T, sub string, status int, info map[string]any) (*oidc.Client, *http.Request) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/userinfo" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.MarshalWrite(w, info); err != nil {
			t.Errorf("encode userinfo: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	client := oidc.New(oidc.Config{
		AuthURL:         srv.URL,
		ClientID:        "cid",
		ClientSecret:    "secret",
		RedirectURL:     "http://localhost/callback",
		CookieKey:       "0123456789abcdef0123456789abcdef",
		InsecureCookies: true,
	})
	if client == nil {
		t.Fatal("oidc.New returned nil for a complete config")
	}

	rec := httptest.NewRecorder()
	err := client.SetSession(rec, &oidc.Session{
		AccessToken: unsignedJWT(t, sub),
		Expiry:      time.Now().Add(time.Hour),
		User:        oidc.User{Identity: authkit.Identity{Sub: sub}},
	})
	if err != nil {
		t.Fatalf("SetSession: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	for _, c := range rec.Result().Cookies() {
		req.AddCookie(c)
	}
	return client, req
}

// TestUserIsNilWithoutASession keeps the read path anonymous: no cookie means
// no user, never an error and never a made-up principal.
func TestUserIsNilWithoutASession(t *testing.T) {
	client, _ := sessionClient(t, "u1", http.StatusOK, map[string]any{})
	id := authn.New(client, false)

	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	if got := id.User(httptest.NewRecorder(), req); got != nil {
		t.Fatalf("User() = %+v, want nil for a request with no session cookie", got)
	}
}

// TestUserMapsTheProfile checks that the API user carries the subject from the
// session and the display fields the issuer's /userinfo reports.
func TestUserMapsTheProfile(t *testing.T) {
	client, req := sessionClient(t, "user-42", http.StatusOK, map[string]any{
		"sub":     "user-42",
		"name":    "Ada Lovelace",
		"picture": "https://img.example/ada.png",
	})
	got := authn.New(client, false).User(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("User() = nil, want the signed-in user")
	}
	if got.Sub != "user-42" || got.Name != "Ada Lovelace" || got.Avatar != "https://img.example/ada.png" {
		t.Fatalf("User() = %+v, want sub user-42, name Ada Lovelace and the picture URL", got)
	}
}

// TestUserSurvivesAFailingUserinfo pins that a profile lookup failure degrades
// to a user with a subject and no display name rather than signing the reader
// out of commenting.
func TestUserSurvivesAFailingUserinfo(t *testing.T) {
	client, req := sessionClient(t, "user-7", http.StatusInternalServerError, map[string]any{"error": "down"})
	got := authn.New(client, false).User(httptest.NewRecorder(), req)
	if got == nil {
		t.Fatal("User() = nil, want a partial user when /userinfo fails")
	}
	if got.Sub != "user-7" || got.Name != "" || got.Avatar != "" {
		t.Fatalf("User() = %+v, want only the subject user-7", got)
	}
}

// TestEnsureCSRFIssuesAReadableCookie covers the double-submit token: a
// fresh 128-bit hex value, set on the whole site, readable by the page script
// (so not HttpOnly), and Secure exactly when the identity was built secure.
func TestEnsureCSRFIssuesAReadableCookie(t *testing.T) {
	hexToken := regexp.MustCompile(`^[0-9a-f]{32}$`)
	for _, secure := range []bool{true, false} {
		id := authn.New(nil, secure)
		rec := httptest.NewRecorder()
		tok := id.EnsureCSRF(rec, httptest.NewRequest(http.MethodGet, "/api/me", nil))
		if !hexToken.MatchString(tok) {
			t.Fatalf("secure=%v: token %q is not 32 hex characters", secure, tok)
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("secure=%v: %d cookies set, want 1", secure, len(cookies))
		}
		c := cookies[0]
		if c.Name != "aaai-csrf" || c.Value != tok || c.Path != "/" {
			t.Errorf("secure=%v: cookie = %+v, want aaai-csrf=%s on /", secure, c, tok)
		}
		if c.HttpOnly {
			t.Errorf("secure=%v: cookie is HttpOnly, but the page must read it to echo it", secure)
		}
		if c.Secure != secure {
			t.Errorf("secure=%v: cookie Secure = %v", secure, c.Secure)
		}
		if c.SameSite != http.SameSiteLaxMode {
			t.Errorf("secure=%v: SameSite = %v, want Lax", secure, c.SameSite)
		}
	}
}

// TestEnsureCSRFTokensAreFreshAndReused: two readers never share a token, and a
// reader who already holds one keeps it without a new Set-Cookie.
func TestEnsureCSRFTokensAreFreshAndReused(t *testing.T) {
	id := authn.New(nil, true)
	first := id.EnsureCSRF(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	second := id.EnsureCSRF(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if first == second {
		t.Fatalf("two fresh requests got the same token %q", first)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "aaai-csrf", Value: "existing-token"})
	rec := httptest.NewRecorder()
	if got := id.EnsureCSRF(rec, req); got != "existing-token" {
		t.Fatalf("EnsureCSRF() = %q, want the cookie's existing token", got)
	}
	if n := len(rec.Result().Cookies()); n != 0 {
		t.Fatalf("EnsureCSRF() set %d cookies for a reader who already had one", n)
	}

	// An empty cookie is not a token: a new one is issued.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "aaai-csrf", Value: ""})
	if got := id.EnsureCSRF(httptest.NewRecorder(), req); got == "" {
		t.Fatal("EnsureCSRF() returned an empty token for an empty cookie")
	}
}

// TestCheckCSRF is the double-submit rule: the header must equal the cookie,
// and neither may be missing or empty.
func TestCheckCSRF(t *testing.T) {
	id := authn.New(nil, true)
	for _, tc := range []struct {
		name   string
		cookie *http.Cookie
		header string
		want   bool
	}{
		{"matching", &http.Cookie{Name: "aaai-csrf", Value: "abc123"}, "abc123", true},
		{"no cookie", nil, "abc123", false},
		{"empty cookie", &http.Cookie{Name: "aaai-csrf", Value: ""}, "", false},
		{"no header", &http.Cookie{Name: "aaai-csrf", Value: "abc123"}, "", false},
		{"different value", &http.Cookie{Name: "aaai-csrf", Value: "abc123"}, "abc124", false},
		{"header is a prefix", &http.Cookie{Name: "aaai-csrf", Value: "abc123"}, "abc12", false},
		{"header is longer", &http.Cookie{Name: "aaai-csrf", Value: "abc123"}, "abc1234", false},
		{"other cookie name", &http.Cookie{Name: "other", Value: "abc123"}, "abc123", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/comments", nil)
			if tc.cookie != nil {
				req.AddCookie(tc.cookie)
			}
			if tc.header != "" {
				req.Header.Set("X-CSRF-Token", tc.header)
			}
			if got := id.CheckCSRF(req); got != tc.want {
				t.Fatalf("CheckCSRF() = %v, want %v", got, tc.want)
			}
		})
	}
}
