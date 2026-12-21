package accounts

import api "github.com/juanfont/headscale/gen/client/headscale/v0"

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
