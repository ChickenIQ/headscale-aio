package backend

import (
	"errors"

	"gorm.io/gorm"
)

func (b *Backend) FetchAccounts() ([]User, error) {
	var accounts []User
	return accounts, b.db.Find(&accounts).Error
}

func (b *Backend) FetchAccount(userID string) (User, bool) {
	return find(b.db, "id = ?", userID)
}

func find(db *gorm.DB, conds ...any) (User, bool) {
	var a User
	n := db.Limit(1).Find(&a, conds...).RowsAffected

	return a, n == 1
}

func update(db *gorm.DB, userID, column string, value any) error {
	res := db.Model(&User{ID: userID}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return errors.New("user has no UI access")
	}

	return res.Error
}
