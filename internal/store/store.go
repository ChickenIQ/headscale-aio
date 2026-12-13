package store

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"gorm.io/gorm"
)

func New(db *gorm.DB, h *hs.Headscale) (*Store, error) {
	return &Store{db: db, hs: h}, db.AutoMigrate(&accounts.Account{})
}

func (s *Store) FetchAccounts() ([]accounts.Account, error) {
	var accounts []accounts.Account
	return accounts, s.db.Find(&accounts).Error
}

func (s *Store) FetchAccount(userID string) (accounts.Account, bool) {
	return find(s.db, "user_id = ?", userID)
}

func find(db *gorm.DB, conds ...any) (accounts.Account, bool) {
	var a accounts.Account
	n := db.Limit(1).Find(&a, conds...).RowsAffected

	return a, n == 1
}

func update(db *gorm.DB, userID, column string, value any) error {
	res := db.Model(&accounts.Account{UserID: userID}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return errors.New("user has no UI access")
	}

	return res.Error
}
