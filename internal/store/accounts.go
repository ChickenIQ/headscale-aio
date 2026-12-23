package store

import (
	"context"
	"errors"
	"net/mail"

	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (s *Store) CreateAccount(ctx context.Context, name string, role Role) (Account, string, error) {
	if !role.IsValid() {
		return Account{}, "", errUnknownRole
	}

	if !isEmail(name) {
		return Account{}, "", ErrNotEmail
	}

	if _, ok := find(s.db, "lower(name) = lower(?)", name); ok {
		return Account{}, "", ErrNameTaken
	}

	id, created, err := s.hs.CreateUser(ctx, name)
	if err != nil {
		return Account{}, "", err
	}

	token := newToken()
	a := Account{UserID: id, Name: name, Role: role, Hash: hash(token)}

	if err := s.db.Create(&a).Error; err != nil {
		if !created {
			return Account{}, "", ErrNameTaken
		}

		return Account{}, "", errors.Join(err, s.hs.DeleteUser(ctx, id))
	}

	return a, token, nil
}

func (s *Store) RenameAccount(ctx context.Context, userID, name string) error {
	if !isEmail(name) {
		return ErrNotEmail
	}

	if _, ok := find(s.db, "lower(name) = lower(?) AND user_id != ?", name, userID); ok {
		return ErrNameTaken
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := update(tx, userID, "name", name); err != nil {
			return err
		}

		return s.hs.RenameUser(ctx, userID, name)
	})
}

func (s *Store) DeleteAccount(ctx context.Context, userID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if isLastAdmin(tx, userID) {
			return ErrLastAdmin
		}

		if err := s.hs.DeleteUser(ctx, userID); err != nil {
			return err
		}

		return tx.Delete(&Account{UserID: userID}).Error
	})
}

func isEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && types.ValidateUsername(s) == nil
}
