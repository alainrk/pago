package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"pago/api"
	"pago/internal/client"
	"pago/internal/model"
	"pago/internal/repository"

	"gorm.io/gorm"
)

// openAPIPath is where the API description is served. It is public: it only
// lists routes and shapes, and a coding agent must be able to read it.
const openAPIPath = basePath + "/api/openapi.json"

// APIKeyDTO is one API key as shown in Settings. It never has the key
// itself, only the first characters.
type APIKeyDTO struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	ExpiresAt  *time.Time `json:"expiresAt"`
}

// APIKeyCreatedResponse is the reply to making a key: the only time the key
// itself leaves the server.
type APIKeyCreatedResponse struct {
	APIKeyDTO
	Key string `json:"key"`
}

func toAPIKeyDTO(t *model.APIToken) APIKeyDTO {
	return APIKeyDTO{ID: t.ID, Name: t.Name, Prefix: t.Prefix, CreatedAt: t.CreatedAt, LastUsedAt: t.LastUsedAt, ExpiresAt: t.ExpiresAt}
}

// handleAPIKeys lists (GET), makes (POST) and revokes (DELETE) the signed-in
// user's API keys. It is wired behind sessionOnly, so an API key can never
// manage API keys. It is left out of the OpenAPI description on purpose.
func (s *Server) handleAPIKeys(w http.ResponseWriter, r *http.Request) {
	user := client.GetUserFromContext(r.Context())
	if user == nil {
		s.sendJSONError(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.apiKeysList(w, user)
	case http.MethodPost:
		s.apiKeysCreate(w, r, user)
	case http.MethodDelete:
		s.apiKeysDelete(w, r, user)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) apiKeysList(w http.ResponseWriter, user *model.User) {
	tokens, err := s.repositories.Auth.ListAPITokens(user.TgID)
	if err != nil {
		s.logger.Errorf("Failed to list API keys for %d: %v", user.TgID, err)
		s.sendJSONError(w, "Failed to load API keys", http.StatusInternalServerError)
		return
	}
	keys := make([]APIKeyDTO, len(tokens))
	for i := range tokens {
		keys[i] = toAPIKeyDTO(&tokens[i])
	}
	s.sendJSONSuccess(w, map[string]any{"keys": keys, "max": repository.MaxAPIKeys})
}

func (s *Server) apiKeysCreate(w http.ResponseWriter, r *http.Request, user *model.User) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		s.sendJSONError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	key, tok, err := s.repositories.Auth.CreateAPIToken(user.TgID, req.Name)
	switch {
	case errors.Is(err, repository.ErrAPIKeyNameRequired):
		s.sendJSONError(w, "Give the key a name", http.StatusBadRequest)
	case errors.Is(err, repository.ErrAPIKeyNameTooLong):
		s.sendJSONError(w, "The name is too long", http.StatusBadRequest)
	case errors.Is(err, repository.ErrTooManyAPIKeys):
		s.sendJSONError(w, "You have reached the limit of API keys. Revoke one first.", http.StatusBadRequest)
	case err != nil:
		s.logger.Errorf("Failed to create API key for %d: %v", user.TgID, err)
		s.sendJSONError(w, "Failed to create the API key", http.StatusInternalServerError)
	default:
		s.logger.Infof("API key %d created for %d", tok.ID, user.TgID)
		// The key must never sit in a cache.
		w.Header().Set("Cache-Control", "no-store")
		s.sendJSONSuccess(w, APIKeyCreatedResponse{APIKeyDTO: toAPIKeyDTO(tok), Key: key})
	}
}

func (s *Server) apiKeysDelete(w http.ResponseWriter, r *http.Request, user *model.User) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&req); err != nil || req.ID == 0 {
		s.sendJSONError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	err := s.repositories.Auth.DeleteAPIToken(req.ID, user.TgID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		s.sendJSONError(w, "API key not found", http.StatusNotFound)
		return
	}
	if err != nil {
		s.logger.Errorf("Failed to revoke API key %d for %d: %v", req.ID, user.TgID, err)
		s.sendJSONError(w, "Failed to revoke the API key", http.StatusInternalServerError)
		return
	}
	s.logger.Infof("API key %d revoked for %d", req.ID, user.TgID)
	s.sendJSONSuccess(w, MessageResponse{Message: "API key revoked"})
}

// handleOpenAPI serves the OpenAPI description of the API, with no sign-in.
func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write(api.SwaggerJSON)
}
