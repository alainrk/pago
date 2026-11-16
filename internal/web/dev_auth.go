//go:build dev

package web

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
)

// devLoginMaxBodyBytes bounds the body of POST /web/dev/login: plenty for a
// single {"email": "..."} field.
const devLoginMaxBodyBytes = 1 << 10

// registerDevAuthRoutes adds POST /web/dev/login, but only when both gates
// are open: this file is compiled in (the dev build tag) and PAGO_DEV_AUTH=1
// is set at runtime. Without the tag, dev_auth_noop.go is built instead and
// the route does not exist at all, so a release binary answers it like any
// unknown path. The route is not in the OpenAPI docs on purpose.
func (s *Server) registerDevAuthRoutes(mux *http.ServeMux) {
	if os.Getenv("PAGO_DEV_AUTH") != "1" {
		return
	}
	s.logger.Warn("DEV AUTH IS ON: POST /web/dev/login signs anyone in as any email, with no check at all. Use it only for local development.")
	mux.HandleFunc("POST "+basePath+"/dev/login", s.handleDevLogin)
}

// handleDevLogin signs in as the account with the given email, creating it
// if needed, with no Google and no passkey. It exists so the app can be
// tried locally, also from a phone on the LAN, where Google sign-in and
// passkeys do not work. It answers like GET /api/me and sets the session
// cookie the same way a real sign-in does.
func (s *Server) handleDevLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, devLoginMaxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(req.Email)
	if email == "" {
		s.sendJSONError(w, "email is required", http.StatusBadRequest)
		return
	}

	user, err := s.repositories.Auth.DB.DevSignIn(email)
	if err != nil {
		s.logger.Errorf("dev login: %v", err)
		s.sendJSONError(w, "Dev login failed", http.StatusInternalServerError)
		return
	}
	session, err := s.repositories.Auth.CreateWebSession(user.TgID)
	if err != nil {
		s.logger.Errorf("dev login: create session: %v", err)
		s.sendJSONError(w, "Dev login failed", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, r, session.ID)
	s.sendJSONSuccess(w, buildMeResponse(user))
}
