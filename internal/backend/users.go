package backend

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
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
	if !auth.CurrentAccount(ctx).AtLeast(auth.Viewer) {
		return User{}, auth.ErrDenied
	}

	a, err := b.auth.FindAccount(id)
	if err != nil {
		return User{}, err
	}

	u, err := value(b.v0.GetUserWithResponse(ctx, id))
	if err != nil {
		return User{}, err
	}

	return User{Id: id, User: *u, Account: a}, nil
}

func (b *Backend) CreateUser(ctx context.Context, name string, role auth.Role) (auth.Account, string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.Account{}, "", auth.ErrDenied
	}

	return b.createUser(ctx, name, role)
}

func (b *Backend) RenameUser(ctx context.Context, id, name string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	err := check(b.v0.UpdateUserWithResponse(ctx, id, v0.UpdateUserBody{Name: &name}))
	if hasStatus(err, http.StatusConflict) {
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
	if hasStatus(err, http.StatusNotFound) && target.Id != "" {
		return nil
	}

	return err
}

func (b *Backend) FixUser(ctx context.Context, id, name string, role auth.Role) (string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	target, err := b.auth.FindAccount(id)
	if err != nil && !errors.Is(err, auth.ErrNotFound) {
		return "", err
	}

	hu, err := value(b.v0.GetUserWithResponse(ctx, id))
	if hasStatus(err, http.StatusNotFound) && target.Id != "" {
		hu, err := b.createHsUser(ctx, name)
		if err != nil {
			return "", err
		}

		if err := b.auth.MoveAccount(id, hu.Id); err != nil {
			return "", errors.Join(err, b.deleteHsUser(ctx, hu.Id))
		}

		return "", nil
	}

	if err != nil {
		return "", err
	}

	if hu.Email != "" || hu.DisplayName != "" || hu.ProfilePicUrl != "" {
		if err := check(b.v0.UpdateUserWithResponse(ctx, id, v0.UpdateUserBody{DisplayName: new(""), Email: new(""), ProfilePicUrl: new("")})); err != nil {
			return "", err
		}
	}

	if target.Id != "" || role == "" {
		return "", nil
	}

	_, token, err := b.auth.CreateAccount(hu.Id, role)
	return token, err
}

func (b *Backend) SetupAdmin(ctx context.Context, name string) (string, error) {
	users, err := b.v0.ListUsersAll(ctx, nil)
	if err != nil {
		return "", err
	}

	i := slices.IndexFunc(users, func(u v0.User) bool { return u.Name == name })
	if i < 0 {
		_, token, err := b.createUser(ctx, name, auth.Admin)
		return token, err
	}

	id := users[i].Id
	if _, err := b.auth.FindAccount(id); errors.Is(err, auth.ErrNotFound) {
		_, token, err := b.auth.CreateAccount(id, auth.Admin)
		return token, err
	}

	if err := b.auth.SetAccountRole(id, auth.Admin); err != nil {
		return "", err
	}

	return b.auth.RotateAccountToken(id)
}

func (b *Backend) createUser(ctx context.Context, name string, role auth.Role) (auth.Account, string, error) {
	hu, err := b.createHsUser(ctx, name)
	if err != nil {
		return auth.Account{}, "", err
	}

	return b.auth.CreateAccount(hu.Id, role)
}

func (b *Backend) deleteHsUser(ctx context.Context, id string) error {
	return check(b.v0.DeleteUserWithResponse(ctx, id, &v0.DeleteUserParams{WithNodes: new(true)}))
}

func (b *Backend) createHsUser(ctx context.Context, name string) (*v0.User, error) {
	hu, err := value(b.v0.CreateUserWithResponse(ctx, v0.CreateUserBody{Name: name}))
	if hasStatus(err, http.StatusConflict) {
		return nil, ErrNameTaken
	}

	return hu, err
}
