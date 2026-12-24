package backend

import (
	"context"
	"errors"
	"net/mail"

	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (b *Backend) CreateAccount(ctx context.Context, name string, role Role) (Account, string, error) {
	if !role.IsValid() {
		return Account{}, "", errUnknownRole
	}

	if !isEmail(name) {
		return Account{}, "", ErrNotEmail
	}

	if _, ok := find(b.db, "lower(name) = lower(?)", name); ok {
		return Account{}, "", ErrNameTaken
	}

	id, created, err := b.CreateUser(ctx, name)
	if err != nil {
		return Account{}, "", err
	}

	token := newToken()
	a := Account{UserID: id, Name: name, Role: role, Hash: hash(token)}

	if err := b.db.Create(&a).Error; err != nil {
		if !created {
			return Account{}, "", ErrNameTaken
		}

		return Account{}, "", errors.Join(err, b.DeleteUser(ctx, id))
	}

	return a, token, nil
}

func (b *Backend) RenameAccount(ctx context.Context, userID, name string) error {
	if !isEmail(name) {
		return ErrNotEmail
	}

	if _, ok := find(b.db, "lower(name) = lower(?) AND user_id != ?", name, userID); ok {
		return ErrNameTaken
	}

	return b.db.Transaction(func(tx *gorm.DB) error {
		if err := update(tx, userID, "name", name); err != nil {
			return err
		}

		return b.RenameUser(ctx, userID, name)
	})
}

func (b *Backend) DeleteAccount(ctx context.Context, userID string) error {
	return b.db.Transaction(func(tx *gorm.DB) error {
		if isLastAdmin(tx, userID) {
			return ErrLastAdmin
		}

		if err := b.DeleteUser(ctx, userID); err != nil {
			return err
		}

		return tx.Delete(&Account{UserID: userID}).Error
	})
}

func isEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && types.ValidateUsername(s) == nil
}
