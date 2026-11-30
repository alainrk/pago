package repository

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"pago/internal/db"
	"pago/internal/model"
)

var ErrInvalidToken = errors.New("invalid or expired token")

const (
	// APIKeyPrefix starts every key made in the app, so a key is easy to
	// spot in a config file or a leak scan.
	APIKeyPrefix = "pago_"
	// MaxAPIKeys is how many keys one account can have at a time.
	MaxAPIKeys = 3
	// apiKeyNameMax is the longest name a key can have.
	apiKeyNameMax = 100
	// apiKeyRandomBytes is the amount of randomness in a key.
	apiKeyRandomBytes = 32
	// apiKeyShownChars is how much of the key is kept in clear, to help
	// people tell their keys apart. It fits the prefix column.
	apiKeyShownChars = 12
)

var (
	ErrAPIKeyNameRequired = errors.New("a name is required")
	ErrAPIKeyNameTooLong  = errors.New("the name is too long")
	ErrTooManyAPIKeys     = db.ErrTooManyAPITokens
)

type Auth struct {
	Repository
}

// GenerateSessionID generates a secure session ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// CreateWebSession creates a new web session for a user
func (r *Auth) CreateWebSession(tgID int64) (*model.WebSession, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, err
	}

	smin := os.Getenv("SESSION_DURATION_MIN")
	expMin, err := strconv.Atoi(smin)
	if err != nil {
		r.Logger.Errorf("Failed to parse SESSION_DURATION_MIN: %v, defaulting to 7 days", err)
		expMin = 10080
	}

	session := &model.WebSession{
		ID:        sessionID,
		TgID:      tgID,
		ExpiresAt: time.Now().UTC().Add(time.Duration(expMin) * time.Minute),
	}

	if err := r.DB.CreateWebSession(session); err != nil {
		return nil, err
	}

	return session, nil
}

// GetWebSession retrieves a web session by ID
func (r *Auth) GetWebSession(sessionID string) (*model.WebSession, error) {
	return r.DB.GetWebSession(sessionID)
}

// DeleteWebSession deletes a web session
func (r *Auth) DeleteWebSession(sessionID string) error {
	return r.DB.DeleteWebSession(sessionID)
}

// CleanupExpiredTokens removes expired sessions and Google sign-in states
func (r *Auth) CleanupExpiredTokens() error {
	return r.DB.CleanupExpiredAuthData()
}

// LookupAPIToken validates a bearer token string and returns the associated user.
// The token is sha256-hashed before DB lookup; only the hash is stored.
// Returns ErrInvalidToken if the token is missing, expired, or unknown.
func (r *Auth) LookupAPIToken(token string) (*model.User, *model.APIToken, error) {
	if token == "" {
		return nil, nil, ErrInvalidToken
	}
	sum := sha256.Sum256([]byte(token))
	hash := hex.EncodeToString(sum[:])

	apiTok, err := r.DB.GetAPITokenByHash(hash)
	if err != nil {
		return nil, nil, ErrInvalidToken
	}
	if !apiTok.IsValid() {
		return nil, nil, ErrInvalidToken
	}
	user, err := r.DB.GetUser(apiTok.TgID)
	if err != nil {
		return nil, nil, ErrInvalidToken
	}
	return user, apiTok, nil
}

// TouchAPIToken updates the last-used timestamp on a token (fire-and-forget OK).
func (r *Auth) TouchAPIToken(id int64) error {
	return r.DB.TouchAPITokenLastUsed(id)
}

// CreateAPIToken makes a new API key for a user and returns the key itself.
// This is the only time the key exists in clear: only its SHA-256 hash is
// stored, so the caller must show it to the user right away.
func (r *Auth) CreateAPIToken(tgID int64, name string) (string, *model.APIToken, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil, ErrAPIKeyNameRequired
	}
	if utf8.RuneCountInString(name) > apiKeyNameMax {
		return "", nil, ErrAPIKeyNameTooLong
	}

	buf := make([]byte, apiKeyRandomBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, err
	}
	key := APIKeyPrefix + base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(key))

	tok := &model.APIToken{
		TgID:      tgID,
		Name:      name,
		TokenHash: hex.EncodeToString(sum[:]),
		Prefix:    key[:apiKeyShownChars],
	}
	if err := r.DB.CreateAPIToken(tok, MaxAPIKeys); err != nil {
		return "", nil, err
	}
	return key, tok, nil
}

// ListAPITokens returns the user's API keys, newest first.
func (r *Auth) ListAPITokens(tgID int64) ([]model.APIToken, error) {
	return r.DB.ListAPITokens(tgID)
}

// DeleteAPIToken revokes one of the user's own API keys.
func (r *Auth) DeleteAPIToken(id, tgID int64) error {
	return r.DB.DeleteAPIToken(id, tgID)
}
