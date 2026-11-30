package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func limiterServer() *Server {
	return &Server{loginLimiter: make(map[string]*limiterEntry)}
}

// All keys of one account share one budget, and accounts do not share.
func TestAPIKeyLimitIsPerAccount(t *testing.T) {
	s := limiterServer()
	for i := range apiKeyBurst {
		if !s.allowAPIKey(1) {
			t.Fatalf("request %d was limited", i+1)
		}
	}
	if s.allowAPIKey(1) {
		t.Fatal("request over the limit was allowed")
	}
	if !s.allowAPIKey(2) {
		t.Fatal("another account was limited too")
	}
}

// Wrong keys use up the visitor's tries. Checking alone does not.
func TestBadKeysAreLimitedPerVisitor(t *testing.T) {
	s := limiterServer()
	for range badKeyBurst * 2 {
		if s.tooManyBadKeys("203.0.113.1") {
			t.Fatal("checking used up tries")
		}
	}
	for range badKeyBurst {
		s.noteBadKey("203.0.113.1")
	}
	if !s.tooManyBadKeys("203.0.113.1") {
		t.Fatal("visitor is not blocked after too many wrong keys")
	}
	if s.tooManyBadKeys("203.0.113.2") {
		t.Fatal("another visitor is blocked too")
	}
}

func TestSendRateLimited(t *testing.T) {
	s := testGoogleServer(t)
	for wait, want := range map[string]string{"api": "1", "bad": "6"} {
		w := httptest.NewRecorder()
		if wait == "api" {
			s.sendRateLimited(w, apiKeyEvery)
		} else {
			s.sendRateLimited(w, badKeyEvery)
		}
		if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") != want {
			t.Errorf("%s: got %d, Retry-After %q", wait, w.Code, w.Header().Get("Retry-After"))
		}
	}
}

// An API key must not reach account management, a session must.
func TestSessionOnlyRefusesAPIKeys(t *testing.T) {
	s := testGoogleServer(t)
	called := false
	h := s.sessionOnly(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	r := httptest.NewRequest(http.MethodPost, "/web/api/keys", strings.NewReader(`{"name":"x"}`))
	r.Header.Set("Authorization", "Bearer pago_x")
	w := httptest.NewRecorder()
	h(w, r)
	if w.Code != http.StatusForbidden || called {
		t.Fatalf("bearer: got %d, handler called: %v", w.Code, called)
	}

	w = httptest.NewRecorder()
	h(w, httptest.NewRequest(http.MethodGet, "/web/api/keys", nil))
	if w.Code != http.StatusOK || !called {
		t.Fatalf("session: got %d, handler called: %v", w.Code, called)
	}
}

// The API description is public and is valid JSON that names the bearer auth.
func TestOpenAPIIsServedWithoutSignIn(t *testing.T) {
	s := testGoogleServer(t)
	w := httptest.NewRecorder()
	Router(s).ServeHTTP(w, httptest.NewRequest(http.MethodGet, openAPIPath, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("got %d", w.Code)
	}
	var doc struct {
		BasePath            string                    `json:"basePath"`
		Paths               map[string]any            `json:"paths"`
		SecurityDefinitions map[string]map[string]any `json:"securityDefinitions"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.BasePath != "/web" || doc.Paths["/api/transactions/create"] == nil || doc.SecurityDefinitions["BearerAuth"] == nil {
		t.Fatalf("unexpected description: basePath=%q paths=%d", doc.BasePath, len(doc.Paths))
	}
	// Key management is for the web app only, so it is not advertised.
	if doc.Paths["/api/keys"] != nil {
		t.Fatal("/api/keys must not be in the description")
	}
}

func TestAPIKeysNeedSignIn(t *testing.T) {
	s := testGoogleServer(t)
	w := httptest.NewRecorder()
	Router(s).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/web/api/keys", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}
