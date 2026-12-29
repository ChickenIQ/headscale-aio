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

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func update(db *gorm.DB, id, column string, value any) error {
	res := db.Model(&User{Id: id}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNoUser
	}

	return res.Error
}

func find(db *gorm.DB, conds ...any) (User, error) {
	var a User
	res := db.Limit(1).Find(&a, conds...)
	if res.Error != nil {
		return User{}, res.Error
	}

	if res.RowsAffected == 0 {
		return User{}, ErrNoUser
	}

	return a, nil
}

func isLastAdmin(db *gorm.DB, id string) bool {
	_, err := find(db, "role = ? AND id <> ?", Admin, id)
	return err != nil
}

func newToken() (string, string) {
	token := NewToken()
	return token, Hash(token)
}

func everything() map[Permission]Scope {
	m := map[Permission]Scope{}
	for p := range permissionCount {
		m[p] = Everyone
	}

	return m
}
