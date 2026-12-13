package accounts

import api "github.com/juanfont/headscale/gen/client/headscale/v0"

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
	case Admin:
		return 3
	}

	return 0
}
