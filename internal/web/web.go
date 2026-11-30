// Package web implements the web server functionalities for the "static" dashboard.
package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	basePath = "/web"
)

func Router(s *Server) http.Handler {
	mux := http.NewServeMux()

	// Serve static files with directory listing disabled and null byte protection
	staticFS := noDirFileSystem{http.Dir("./web/static")}
	mux.Handle(basePath+"/static/", http.StripPrefix(basePath+"/static/", http.FileServer(staticFS)))

	// Old dashboard and sign-out
	mux.HandleFunc(basePath+"/", s.handleHome)
	mux.HandleFunc(basePath+"/login", s.handleLogin)
	mux.HandleFunc(basePath+"/logout", s.handleLogout)

	// Google sign-in (the only way to create a new account)
	mux.HandleFunc(basePath+"/auth/methods", s.handleAuthMethods)
	mux.HandleFunc(basePath+"/auth/google/start", s.rateLimit(s.handleGoogleStart))
	mux.HandleFunc(googleCallbackPath, s.rateLimit(s.handleGoogleCallback))

	// WebAuthn/Passkey routes (public)
	mux.HandleFunc(basePath+"/auth/passkey/check", s.rateLimit(s.handlePasskeyCheck))
	mux.HandleFunc(basePath+"/auth/passkey/begin-login", s.rateLimit(s.handlePasskeyBeginLogin))
	mux.HandleFunc(basePath+"/auth/passkey/finish-login", s.rateLimit(s.handlePasskeyFinishLogin))

	// Dev-only sign-in: only in -tags dev builds with PAGO_DEV_AUTH=1.
	s.registerDevAuthRoutes(mux)

	// Dashboard routes (protected)
	mux.HandleFunc(basePath+"/dashboard", s.requireAuth(s.handleDashboard))
	mux.HandleFunc(basePath+"/api/transactions", s.requireAuth(s.handleAPITransactions))
	mux.HandleFunc(basePath+"/api/transactions/create", s.requireAuth(s.handleAPICreateTransaction))
	mux.HandleFunc(basePath+"/api/transactions/delete", s.requireAuth(s.handleAPIDeleteTransaction))
	mux.HandleFunc(basePath+"/api/transactions/edit", s.requireAuth(s.handleAPIEditTransaction))
	mux.HandleFunc(basePath+"/api/transactions/clone", s.requireAuth(s.handleAPICloneTransaction))
	mux.HandleFunc(basePath+"/api/transactions/search", s.requireAuth(s.handleAPISearchTransactions))
	mux.HandleFunc(basePath+"/api/transactions/export", s.requireAuth(s.handleAPIExportTransactions))
	mux.HandleFunc(basePath+"/api/categories", s.requireAuth(s.handleAPICategories))
	mux.HandleFunc(basePath+"/api/stats", s.requireAuth(s.handleAPIStats))
	mux.HandleFunc(basePath+"/api/budget", s.requireAuth(s.handleAPIBudget))
	mux.HandleFunc(basePath+"/api/recurring", s.requireAuth(s.handleAPIRecurring))
	mux.HandleFunc(basePath+"/api/recurring/create", s.requireAuth(s.handleAPICreateRecurring))
	mux.HandleFunc(basePath+"/api/recurring/edit", s.requireAuth(s.handleAPIEditRecurring))
	mux.HandleFunc(basePath+"/api/recurring/delete", s.requireAuth(s.handleAPIDeleteRecurring))
	mux.HandleFunc(basePath+"/api/analytics/monthly", s.requireAuth(s.handleAPIAnalyticsMonthly))
	mux.HandleFunc(basePath+"/api/analytics/trend", s.requireAuth(s.handleAPIAnalyticsTrend))
	mux.HandleFunc(basePath+"/api/analytics/year", s.requireAuth(s.handleAPIAnalyticsYear))
	mux.HandleFunc(basePath+"/api/analytics/year-categories", s.requireAuth(s.handleAPIAnalyticsYearCategories))
	mux.HandleFunc(basePath+"/api/me", s.requireAuth(s.handleAPIMe))
	mux.HandleFunc(basePath+"/api/transactions/parse", s.requireAuth(s.handleAPIParseTransaction))
	mux.HandleFunc(basePath+"/api/ai-consent", s.requireAuth(s.handleAIConsent))
	mux.HandleFunc(basePath+"/api/transactions/duplicates", s.requireAuth(s.handleAPIDuplicateCheck))

	// API keys (protected, web app only) and the public API description
	mux.HandleFunc(basePath+"/api/keys", s.requireAuth(s.sessionOnly(s.handleAPIKeys)))
	mux.HandleFunc(openAPIPath, s.handleOpenAPI)

	// WebAuthn/Passkey management (protected, web app only)
	mux.HandleFunc(basePath+"/api/passkey/begin-register", s.requireAuth(s.sessionOnly(s.handlePasskeyBeginRegister)))
	mux.HandleFunc(basePath+"/api/passkey/finish-register", s.requireAuth(s.sessionOnly(s.handlePasskeyFinishRegister)))
	mux.HandleFunc(basePath+"/api/passkey/list", s.requireAuth(s.sessionOnly(s.handlePasskeyList)))
	mux.HandleFunc(basePath+"/api/passkey/delete", s.requireAuth(s.sessionOnly(s.handlePasskeyDelete)))

	// CORS runs first so preflight requests are answered before anything else.
	return s.corsMiddleware(s.securityHeadersMiddleware(s.loggingMiddleware(mux)))
}

// noDirFileSystem wraps http.FileSystem to disable directory listing
// and protect against null byte injection
type noDirFileSystem struct {
	fs http.FileSystem
}

func (nfs noDirFileSystem) Open(path string) (http.File, error) {
	// Protect against null byte injection
	if strings.Contains(path, "\x00") {
		return nil, os.ErrNotExist
	}

	f, err := nfs.fs.Open(path)
	if err != nil {
		return nil, err
	}

	s, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	// Deny directory listing
	if s.IsDir() {
		index := filepath.Join(path, "index.html")
		if _, err := nfs.fs.Open(index); err != nil {
			_ = f.Close()
			return nil, os.ErrNotExist
		}
	}

	return f, nil
}
