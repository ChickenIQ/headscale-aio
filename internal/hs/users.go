package hs

import (
	"context"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) CreateUser(ctx context.Context, name string) (string, error) {
	user, err := value(h.Client.CreateUserWithResponse(ctx, api.CreateUserBody{Name: name}))
	if err != nil {
		return "", err
	}

	return user.Id, nil
}

func (h *Headscale) RenameUser(ctx context.Context, id, name string) error {
	return check(h.Client.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{Name: &name}))
}

func (h *Headscale) DeleteUser(ctx context.Context, id string) error {
	return check(h.Client.DeleteUserWithResponse(ctx, id, &api.DeleteUserParams{WithNodes: new(true)}))
}
