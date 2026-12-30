package auth

func (a Account) AtLeast(r Role) bool {
	return ranks[a.Role] > 0 && ranks[a.Role] >= ranks[r]
}

func (a Account) CanAccess(ownerID string) bool {
	return a.AtLeast(Admin) || ownerID == a.Id
}

func ParseRole(s string) (Role, error) {
	if _, ok := ranks[Role(s)]; !ok {
		return "", ErrUnknownRole
	}

	return Role(s), nil
}
