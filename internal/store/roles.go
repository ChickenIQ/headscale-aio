package store

import (
	"github.com/chickeniq/headscale-aio/internal/accounts"
	"gorm.io/gorm"
)

func (s *Store) SetRole(userID string, role accounts.Role) error {
	if !role.IsValid() {
		return errUnknownRole
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if role != accounts.Admin && isLastAdmin(tx, userID) {
			return errLastAdmin
		}

		return update(tx, userID, "role", role)
	})
}

func (s *Store) HasAdmin() bool {
	_, ok := find(s.db, "role = ?", accounts.Admin)
	return ok
}

func isLastAdmin(db *gorm.DB, userID string) bool {
	_, other := find(db, "role = ? AND user_id <> ?", accounts.Admin, userID)
	return !other
}
