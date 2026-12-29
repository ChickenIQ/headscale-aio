package auth

func (a User) Can(p Permission) bool {
	return a.scope(p) != 0
}

func (a User) CanForAll(p Permission) bool {
	return a.scope(p)&Everyone != 0
}

func (a User) CanFor(p Permission, owner User) bool {
	s := a.scope(p)

	switch {
	case s&Everyone != 0:
		return true
	case owner.Id != "" && owner.Id == a.Id:
		return s&Own != 0
	case !owner.Role.IsValid():
		return false
	case owner.Role.rank() > 0 && owner.Role.rank() < a.Role.rank():
		return s&LowerRoles != 0
	case owner.Role == a.Role:
		return s&SameRole != 0
	}

	return false
}

func (a User) scope(p Permission) Scope {
	var s Scope
	for role, perms := range grants {
		if role == a.Role || role.rank() > 0 && a.Role.rank() >= role.rank() {
			s |= perms[p]
		}
	}

	return s
}

func (a User) IsValid() bool {
	return a.Id != "" && a.Role.IsValid()
}

func (r Role) IsValid() bool {
	_, ok := grants[r]
	return ok
}

func (r Role) rank() int {
	return ranks[r]
}
