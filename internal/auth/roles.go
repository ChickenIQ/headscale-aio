package auth

func (a Account) CanManage(ownerID string) bool {
	return a.IsAdmin() || a.Role.AtLeast(Member) && a.ID == ownerID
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
	return ranks[r]
}
