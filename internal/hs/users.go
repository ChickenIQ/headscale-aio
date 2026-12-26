package hs

import (
	"context"
	"net/http"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) FetchUsers(ctx context.Context) ([]v0.User, error) {
	return h.v0.ListUsersAll(ctx, nil)
}

func (h *Headscale) FetchUser(ctx context.Context, id string) (*v0.User, error) {
	return value(h.v0.GetUserWithResponse(ctx, id))
}

func (h *Headscale) CreateUser(ctx context.Context, name string) (*v0.User, error) {
	hu, err := value(h.v0.CreateUserWithResponse(ctx, v0.CreateUserBody{Name: name}))
	if hasStatus(err, http.StatusConflict) {
		return nil, ErrNameTaken
	}

	return hu, err
}

func (h *Headscale) RenameUser(ctx context.Context, id, name string) error {
	err := check(h.v0.UpdateUserWithResponse(ctx, id, v0.UpdateUserBody{Name: &name}))
	if hasStatus(err, http.StatusConflict) {
		return ErrNameTaken
	}

	return err
}

func (h *Headscale) DeleteUser(ctx context.Context, id string) error {
	return check(h.v0.DeleteUserWithResponse(ctx, id, &v0.DeleteUserParams{WithNodes: new(true)}))
}

func (h *Headscale) ClearUserProfile(ctx context.Context, id string) error {
	return check(h.v0.UpdateUserWithResponse(ctx, id, v0.UpdateUserBody{DisplayName: new(""), Email: new(""), ProfilePicUrl: new("")}))
}
