package auth

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

func (s *Auth) AccountFromToken(token string) (Account, error) {
	a, err := s.fromHash(hashToken(strings.TrimSpace(token)))
	if errors.Is(err, ErrNotFound) {
		return Account{}, ErrToken
	}

	return a, err
}

func (s *Auth) CreateAccount(id string, role Role) (Account, string, error) {
	token := NewToken()
	a := Account{Id: id, Role: role, Hash: hashToken(token)}
	return a, token, s.db.Create(&a).Error
}

func (s *Auth) RemoveAccount(id string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if isLastAdmin(tx, id) {
			return ErrLastAdmin
		}

		return tx.Delete(&Account{Id: id}).Error
	})
}

func (s *Auth) RotateAccountToken(id string) (string, error) {
	token := NewToken()
	return token, update(s.db, id, "hash", hashToken(token))
}

func (s *Auth) SetAccountRole(id string, role Role) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if _, err := find(tx, "id = ?", id); err != nil {
			return err
		}

		if role != Admin && isLastAdmin(tx, id) {
			return ErrLastAdmin
		}

		return update(tx, id, "role", role)
	})
}

func (s *Auth) MoveAccount(id, newID string) error {
	return update(s.db, id, "id", newID)
}

func (s *Auth) FindAccount(id string) (Account, error) {
	return find(s.db, "id = ?", id)
}

func (s *Auth) ListAccounts() ([]Account, error) {
	var accounts []Account
	return accounts, s.db.Find(&accounts).Error
}

func (s *Auth) HasAdmin() bool {
	_, err := find(s.db, "role = ?", Admin)
	return err == nil
}

func (s *Auth) fromHash(hash string) (Account, error) {
	if hash == "" {
		return Account{}, ErrNotFound
	}

	a, err := find(s.db, "hash = ?", hash)
	if err != nil {
		return Account{}, err
	}

	if time.Since(a.LastSeen) < time.Minute {
		return a, nil
	}

	return a, update(s.db, a.Id, "last_seen", time.Now())
}
