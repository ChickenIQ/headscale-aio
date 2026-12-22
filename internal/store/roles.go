package store

import (
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"gorm.io/gorm"
)

func (s *Store) SetRole(userID string, role Role) error {
	if !role.IsValid() {
		return errUnknownRole
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if role != Admin && isLastAdmin(tx, userID) {
			return ErrLastAdmin
		}

		return update(tx, userID, "role", role)
	})
}

func (s *Store) HasAdmin() bool {
	_, ok := find(s.db, "role = ?", Admin)
	return ok
}

func isLastAdmin(db *gorm.DB, userID string) bool {
	_, other := find(db, "role = ? AND user_id <> ?", Admin, userID)
	return !other
}

func (a Account) CanManage(owner api.UserOrTags) bool {
	user, err := owner.GetOrEmpty().User.Get()
	return a.IsAdmin() || a.Role.AtLeast(Member) && err == nil && user.Id == a.UserID
}

func (a Account) CanManageRole(r Role) bool {
	return r.IsValid() && (a.IsAdmin() || a.Role == Manager && !r.AtLeast(Manager))
}

func (a Account) IsAdmin() bool {
	return a.Role == Admin
}

func (r Role) AtLeast(min Role) bool {
	return min.IsValid() && r.rank() >= min.rank()
}

func (r Role) IsValid() bool {
	return r.rank() > 0
}

func (r Role) rank() int {
	switch r {
	case Viewer:
		return 1
	case Member:
		return 2
	case Manager:
		return 3
	case Admin:
		return 4
	}

	return 0
}
