package backend

import (
	"context"
	"errors"

	"github.com/chickeniq/headscale-aio/internal/common"
	"gorm.io/gorm"
)

func (b *Backend) CreateAccount(ctx context.Context, name string, role Role) (User, string, error) {
	if !role.IsValid() {
		return User{}, "", errUnknownRole
	}

	if _, ok := find(b.db, "lower(name) = lower(?)", name); ok {
		return User{}, "", ErrNameTaken
	}

	id, created, err := b.CreateUser(ctx, name)
	if err != nil {
		return User{}, "", err
	}

	token := newToken()
	a := User{ID: id, Name: name, Role: role, Hash: common.Hash(token)}

	if err := b.db.Create(&a).Error; err != nil {
		if !created {
			return User{}, "", ErrNameTaken
		}

		return User{}, "", errors.Join(err, b.DeleteUser(ctx, id))
	}

	return a, token, nil
}

func (b *Backend) RenameAccount(ctx context.Context, userID, name string) error {
	if _, ok := find(b.db, "lower(name) = lower(?) AND id != ?", name, userID); ok {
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

		return tx.Delete(&User{ID: userID}).Error
	})
}
