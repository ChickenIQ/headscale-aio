package backend

import (
	"errors"

	"gorm.io/gorm"
)

func (b *Backend) FetchAccounts() ([]Account, error) {
	var accounts []Account
	return accounts, b.db.Find(&accounts).Error
}

func (b *Backend) FetchAccount(userID string) (Account, bool) {
	return find(b.db, "user_id = ?", userID)
}

func find(db *gorm.DB, conds ...any) (Account, bool) {
	var a Account
	n := db.Limit(1).Find(&a, conds...).RowsAffected

	return a, n == 1
}

func update(db *gorm.DB, userID, column string, value any) error {
	res := db.Model(&Account{UserID: userID}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return errors.New("user has no UI access")
	}

	return res.Error
}
