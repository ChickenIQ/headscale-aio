package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"gorm.io/gorm"
)

func NewToken() string {
	return "hsaio_" + rand.Text() + rand.Text()
}

func hashToken(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func update(db *gorm.DB, id, column string, value any) error {
	res := db.Model(&Account{Id: id}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}

	return res.Error
}

func find(db *gorm.DB, conds ...any) (Account, error) {
	var a Account
	res := db.Limit(1).Find(&a, conds...)
	if res.Error != nil {
		return Account{}, res.Error
	}

	if res.RowsAffected == 0 {
		return Account{}, ErrNotFound
	}

	return a, nil
}

func isLastAdmin(db *gorm.DB, id string) bool {
	_, err := find(db, "role = ? AND id <> ?", Admin, id)
	return err != nil
}
