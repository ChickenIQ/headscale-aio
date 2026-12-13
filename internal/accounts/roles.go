package accounts

import (
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"gorm.io/gorm"
)

func (s *Store) SetRole(userID string, role Role) error {
	if !role.isValid() {
		return errUnknownRole
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if role != Admin && isLastAdmin(tx, userID) {
			return errLastAdmin
		}

		return update(tx, userID, "role", role)
	})
}

func (s *Store) HasAdmin() bool {
	_, ok := find(s.db, "role = ?", Admin)
	return ok
}

func (a Account) IsAdmin() bool {
	return a.Role == Admin
}

func (a Account) Owns(owner api.UserOrTags) bool {
	user, err := owner.GetOrEmpty().User.Get()
	return err == nil && user.Id == a.UserID
}

func (a Account) CanManage(owner api.UserOrTags) bool {
	return a.IsAdmin() || a.Role == Member && a.Owns(owner)
}

func (r Role) AtLeast(min Role) bool {
	return min.isValid() && r.rank() >= min.rank()
}

func (r Role) rank() int {
	switch r {
	case Viewer:
		return 1
	case Member:
		return 2
	case Admin:
		return 3
	}

	return 0
}

func (r Role) isValid() bool {
	return r.rank() > 0
}

func isLastAdmin(db *gorm.DB, userID string) bool {
	_, other := find(db, "role = ? AND user_id <> ?", Admin, userID)
	return !other
}
