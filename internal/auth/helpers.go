package auth

import (
	"slices"

	"github.com/chickeniq/headscale-aio/internal/common"
	"gorm.io/gorm"
)

func update(db *gorm.DB, id, column string, value any) error {
	res := db.Model(&Account{ID: id}).Update(column, value)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNoUser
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
		return Account{}, ErrNoUser
	}

	return a, nil
}

func isLastAdmin(db *gorm.DB, id string) bool {
	_, err := find(db, "role = ? AND id <> ?", Admin, id)
	return err != nil
}

func newToken() (string, string) {
	token := common.NewToken()
	return token, common.Hash(token)
}

func allExcept(except ...Permission) map[Permission]Scope {
	m := map[Permission]Scope{}
	for p := range permissionCount {
		if !slices.Contains(except, p) {
			m[p] = Everyone
		}
	}

	return m
}
