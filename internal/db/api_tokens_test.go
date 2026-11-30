package db

import (
	"errors"
	"testing"

	"pago/internal/model"

	"gorm.io/gorm"
)

func TestAPITokensCreateListDelete(t *testing.T) {
	d := testDB(t)
	owner, other := testUser(t, d), testUser(t, d)
	t.Cleanup(func() { d.conn.Exec(`DELETE FROM api_tokens WHERE tg_id IN (?, ?)`, owner, other) })

	newToken := func(tgID int64, name string) *model.APIToken {
		return &model.APIToken{TgID: tgID, Name: name, TokenHash: hashOf(uniq(name)), Prefix: "pago_abc"}
	}

	first := newToken(owner, "first")
	if err := d.CreateAPIToken(first, 2); err != nil {
		t.Fatal(err)
	}
	if err := d.CreateAPIToken(newToken(owner, "second"), 2); err != nil {
		t.Fatal(err)
	}
	if err := d.CreateAPIToken(newToken(owner, "third"), 2); !errors.Is(err, ErrTooManyAPITokens) {
		t.Fatalf("over the limit: got %v", err)
	}
	// The limit is per user.
	if err := d.CreateAPIToken(newToken(other, "theirs"), 2); err != nil {
		t.Fatal(err)
	}

	list, err := d.ListAPITokens(owner)
	if err != nil || len(list) != 2 || list[0].Name != "second" {
		t.Fatalf("list: %+v, %v", list, err)
	}

	// Someone else cannot revoke it.
	if err := d.DeleteAPIToken(first.ID, other); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("delete by another user: got %v", err)
	}
	if err := d.DeleteAPIToken(first.ID, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := d.GetAPITokenByHash(first.TokenHash); err == nil {
		t.Fatal("revoked token can still be found")
	}
	// Revoking frees a slot.
	if err := d.CreateAPIToken(newToken(owner, "fourth"), 2); err != nil {
		t.Fatal(err)
	}
}
