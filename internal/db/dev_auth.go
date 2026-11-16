//go:build dev

package db

import (
	"strings"

	"pago/internal/model"

	"gorm.io/gorm"
)

// DevSignIn finds the account with this email, or creates one, for the
// dev-only POST /web/dev/login (see internal/web/dev_auth.go). An existing
// account is used as it is: its Google link is never touched. A new one gets
// "dev:"+email as its Google sub, the same shape a real Google sign-up
// gives, so the rest of the app sees a normal account.
//
// This file is built only with -tags dev, so release binaries have no such
// method.
func (db *DB) DevSignIn(email string) (*model.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var user model.User
	err := db.conn.Transaction(func(tx *gorm.DB) error {
		found := tx.Where("lower(email) = ?", email).Limit(1).Find(&user)
		if found.Error != nil {
			return found.Error
		}
		if found.RowsAffected > 0 {
			return nil
		}
		created, err := createGoogleUser(tx, GoogleIdentity{Sub: "dev:" + email, Email: email, EmailVerified: true})
		if err != nil {
			return err
		}
		user = *created
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}
