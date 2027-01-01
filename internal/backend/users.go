package backend

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func (b *Backend) FetchUsers(ctx context.Context) ([]User, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Viewer) {
		return nil, auth.ErrDenied
	}

	hsUsers, err := b.v0.ListUsersAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	accounts, err := b.auth.ListAccounts()
	if err != nil {
		return nil, err
	}

	byID := map[string]auth.Account{}
	for _, a := range accounts {
		byID[a.Id] = a
	}

	var users []User
	for _, u := range hsUsers {
		users = append(users, User{Id: u.Id, User: u, Account: byID[u.Id]})
		delete(byID, u.Id)
	}

	for _, a := range accounts {
		if _, ok := byID[a.Id]; ok {
			users = append(users, User{Id: a.Id, Account: a})
		}
	}

	return users, nil
}

func (b *Backend) FetchUser(ctx context.Context, id string) (User, error) {
	users, err := b.FetchUsers(ctx)
	if err != nil {
		return User{}, err
	}

	i := slices.IndexFunc(users, func(u User) bool { return u.Id == id })
	if i < 0 {
		return User{}, auth.ErrNotFound
	}

	return users[i], nil
}

func (b *Backend) CreateUser(ctx context.Context, name string, role auth.Role) (auth.Account, string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.Account{}, "", auth.ErrDenied
	}

	hu, err := b.createHsUser(ctx, name)
	if err != nil {
		return auth.Account{}, "", err
	}

	return b.auth.CreateAccount(hu.Id, role)
}

func (b *Backend) RenameUser(ctx context.Context, id, name string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	err := check(b.v0.UpdateUserWithResponse(ctx, id, v0.UpdateUserBody{Name: &name}))
	if hasCode(err, v0.ProblemCodeNameTaken) {
		return ErrNameTaken
	}

	return err
}

func (b *Backend) SetUserRole(ctx context.Context, id string, role auth.Role) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return b.auth.SetAccountRole(id, role)
}

func (b *Backend) ResetToken(ctx context.Context, id string) (string, error) {
	if !auth.CurrentAccount(ctx).CanAccess(id) {
		return "", auth.ErrDenied
	}

	return b.auth.RotateAccountToken(id)
}

func (b *Backend) DeleteUser(ctx context.Context, id string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	target, err := b.auth.FindAccount(id)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		return err
	}

	if err := b.auth.RemoveAccount(id); err != nil {
		return err
	}

	err = b.deleteHsUser(ctx, id)
	if hasCode(err, v0.ProblemCodeNotFound) && target.Id != "" {
		return nil
	}

	return err
}

func (b *Backend) RepairUser(ctx context.Context, id, name string, role auth.Role) (userID, token string, err error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return "", "", auth.ErrDenied
	}

	u, err := b.FetchUser(ctx, id)
	if err != nil {
		return "", "", err
	}

	if u.User.Id == "" {
		hu, err := b.createHsUser(ctx, name)
		if err != nil {
			return "", "", err
		}

		if err := b.auth.MoveAccount(id, hu.Id); err != nil {
			return "", "", errors.Join(err, b.deleteHsUser(ctx, hu.Id))
		}

		return hu.Id, "", nil
	}

	uid, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return "", "", err
	}

	_, c, err := b.hs.GetState().UpdateUser(types.UserID(uid), func(hu *types.User) error {
		*hu = types.User{Model: hu.Model, Name: cmp.Or(hu.Name, "user-"+id)}
		return nil
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return "", "", ErrNameTaken
	}

	if err != nil {
		return "", "", err
	}

	b.hs.Change(c)
	if role == "" || role == u.Role {
		return id, "", nil
	}

	if u.Account.Id != "" {
		return id, "", b.auth.SetAccountRole(id, role)
	}

	_, token, err = b.auth.CreateAccount(id, role)
	return id, token, err
}

func (b *Backend) deleteHsUser(ctx context.Context, id string) error {
	return check(b.v0.DeleteUserWithResponse(ctx, id, &v0.DeleteUserParams{WithNodes: new(true)}))
}

func (b *Backend) createHsUser(ctx context.Context, name string) (*v0.User, error) {
	hu, err := value(b.v0.CreateUserWithResponse(ctx, v0.CreateUserBody{Name: name}))
	if hasCode(err, v0.ProblemCodeNameTaken) {
		return nil, ErrNameTaken
	}

	return hu, err
}
