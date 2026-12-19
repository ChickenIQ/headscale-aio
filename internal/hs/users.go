package hs

import (
	"context"
	"net/http"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) CreateUser(ctx context.Context, name string) (string, bool, error) {
	user, err := value(h.Client.CreateUserWithResponse(ctx, api.CreateUserBody{Name: name}))
	if err == nil {
		return user.Id, true, nil
	}

	if !hasStatus(err, http.StatusConflict) {
		return "", false, err
	}

	users, lerr := h.Client.ListUsersAll(ctx, &api.ListUsersParams{Name: &name})
	if lerr != nil || len(users) != 1 {
		return "", false, err
	}

	return users[0].Id, false, nil
}

func (h *Headscale) RenameUser(ctx context.Context, id, name string) error {
	return check(h.Client.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{Name: &name}))
}

func (h *Headscale) DeleteUser(ctx context.Context, id string) error {
	err := check(h.Client.DeleteUserWithResponse(ctx, id, &api.DeleteUserParams{WithNodes: new(true)}))
	if hasStatus(err, http.StatusNotFound) {
		return nil
	}

	return err
}
