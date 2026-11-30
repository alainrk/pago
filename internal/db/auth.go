package db

import (
	"errors"
	"time"

	"pago/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CreateWebSession creates a new web session
func (db *DB) CreateWebSession(session *model.WebSession) error {
	return db.conn.Create(session).Error
}

// GetWebSession retrieves a web session by ID
func (db *DB) GetWebSession(sessionID string) (*model.WebSession, error) {
	var session model.WebSession
	result := db.conn.Where("id = ?", sessionID).First(&session)
	if result.Error != nil {
		return nil, result.Error
	}
	return &session, nil
}

// GetWebSessionWithUser retrieves a web session with user data
func (db *DB) GetWebSessionWithUser(sessionID string) (*model.WebSession, error) {
	var session model.WebSession
	result := db.conn.Preload("User").Where("id = ?", sessionID).First(&session)
	if result.Error != nil {
		return nil, result.Error
	}
	return &session, nil
}

// DeleteWebSession deletes a web session
func (db *DB) DeleteWebSession(sessionID string) error {
	return db.conn.Delete(&model.WebSession{}, "id = ?", sessionID).Error
}

// GetAPITokenByHash retrieves an API token by its sha256 hex hash.
func (db *DB) GetAPITokenByHash(hash string) (*model.APIToken, error) {
	var t model.APIToken
	if err := db.conn.Where("token_hash = ?", hash).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// TouchAPITokenLastUsed updates the LastUsedAt timestamp.
func (db *DB) TouchAPITokenLastUsed(id int64) error {
	now := time.Now().UTC()
	return db.conn.Model(&model.APIToken{}).Where("id = ?", id).Update("last_used_at", now).Error
}

// CleanupExpiredAuthData removes expired sessions and Google sign-in states.
func (db *DB) CleanupExpiredAuthData() error {
	now := time.Now().UTC()

	// Delete expired web sessions
	if err := db.conn.Where("expires_at < ?", now).Delete(&model.WebSession{}).Error; err != nil {
		return err
	}

	// Delete expired Google sign-in states
	if err := db.conn.Where("expires_at < ?", now).Delete(&model.OAuthState{}).Error; err != nil {
		return err
	}

	return nil
}

// ErrTooManyAPITokens is returned by CreateAPIToken when the user already
// has the most tokens allowed.
var ErrTooManyAPITokens = errors.New("too many api tokens")

// CreateAPIToken stores a new token, unless the user already has max of
// them. The user row is locked first, so two requests at the same time
// cannot both pass the count.
func (db *DB) CreateAPIToken(t *model.APIToken, maxTokens int) error {
	return db.conn.Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("tg_id").Where("tg_id = ?", t.TgID).First(&user).Error; err != nil {
			return err
		}
		var count int64
		if err := tx.Model(&model.APIToken{}).Where("tg_id = ?", t.TgID).Count(&count).Error; err != nil {
			return err
		}
		if count >= int64(maxTokens) {
			return ErrTooManyAPITokens
		}
		return tx.Omit("User").Create(t).Error
	})
}

// ListAPITokens returns the user's tokens, newest first.
func (db *DB) ListAPITokens(tgID int64) ([]model.APIToken, error) {
	var tokens []model.APIToken
	err := db.conn.Where("tg_id = ?", tgID).Order("created_at DESC, id DESC").Find(&tokens).Error
	return tokens, err
}

// DeleteAPIToken removes one of the user's own tokens. Returns
// gorm.ErrRecordNotFound when the id is unknown or belongs to someone else.
func (db *DB) DeleteAPIToken(id, tgID int64) error {
	result := db.conn.Where("id = ? AND tg_id = ?", id, tgID).Delete(&model.APIToken{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
