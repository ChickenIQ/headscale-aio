package backend

import (
	"context"
	"net/http"
	"slices"

	"github.com/chickeniq/headscale-aio/internal/auth"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) FetchUsers(ctx context.Context) ([]auth.User, error) {
	accounts, err := b.auth.List()
	if err != nil {
		return nil, err
	}

	hsUsers, err := b.v0.ListUsersAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	var users []auth.User
	for _, hu := range hsUsers {
		i := slices.IndexFunc(accounts, func(a auth.Account) bool { return a.ID == hu.Id })
		if i >= 0 {
			users = append(users, auth.User{Account: accounts[i], User: hu})
		}
	}

	return users, nil
}

func (b *Backend) FetchUser(ctx context.Context, id string) (auth.User, error) {
	a, err := b.auth.Find(id)
	if err != nil {
		return auth.User{}, err
	}

	hu, err := value(b.v0.GetUserWithResponse(ctx, id))
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{Account: a, User: *hu}, nil
}

func (b *Backend) FetchSessionUser(ctx context.Context) (auth.User, error) {
	a, err := b.auth.FromSession(ctx)
	if err != nil {
		return auth.User{}, err
	}

	return b.FetchUser(ctx, a.ID)
}

func (b *Backend) FetchAccount(_ context.Context, id string) (auth.Account, error) {
	return b.auth.Find(id)
}

func (b *Backend) CreateUser(ctx context.Context, name string, role auth.Role) (auth.Account, string, error) {
	hu, err := value(b.v0.CreateUserWithResponse(ctx, api.CreateUserBody{Name: name}))
	if hasStatus(err, http.StatusConflict) {
		return auth.Account{}, "", ErrNameTaken
	}

	if err != nil {
		return auth.Account{}, "", err
	}

	return b.auth.Create(hu.Id, role)
}

func (b *Backend) RenameUser(ctx context.Context, id, name string) error {
	err := check(b.v0.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{Name: &name}))
	if hasStatus(err, http.StatusConflict) {
		return ErrNameTaken
	}

	return err
}

func (b *Backend) DeleteUser(ctx context.Context, id string) error {
	if err := b.auth.Delete(id); err != nil {
		return err
	}

	return check(b.v0.DeleteUserWithResponse(ctx, id, &api.DeleteUserParams{WithNodes: new(true)}))
}
