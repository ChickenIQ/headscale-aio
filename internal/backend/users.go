package backend

import (
	"context"
	"net/http"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) CreateUser(ctx context.Context, name string) (string, bool, error) {
	user, err := value(b.Client.CreateUserWithResponse(ctx, api.CreateUserBody{Name: name}))
	if err == nil {
		return user.Id, true, nil
	}

	if !hasStatus(err, http.StatusConflict) {
		return "", false, err
	}

	users, lerr := b.Client.ListUsersAll(ctx, &api.ListUsersParams{Name: &name})
	if lerr != nil || len(users) != 1 {
		return "", false, err
	}

	return users[0].Id, false, nil
}

func (b *Backend) RenameUser(ctx context.Context, id, name string) error {
	return check(b.Client.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{Name: &name}))
}

func (b *Backend) DeleteUser(ctx context.Context, id string) error {
	err := check(b.Client.DeleteUserWithResponse(ctx, id, &api.DeleteUserParams{WithNodes: new(true)}))
	if hasStatus(err, http.StatusNotFound) {
		return nil
	}

	return err
}
