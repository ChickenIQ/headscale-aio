package backend

import (
	"context"
	"net/http"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) FetchUsers(ctx context.Context) ([]api.User, error) {
	return b.v0.ListUsersAll(ctx, nil)
}

func (b *Backend) FetchUser(ctx context.Context, id string) (*api.User, error) {
	return value(b.v0.GetUserWithResponse(ctx, id))
}

func (b *Backend) CreateUser(ctx context.Context, name string) (*api.User, error) {
	hu, err := value(b.v0.CreateUserWithResponse(ctx, api.CreateUserBody{Name: name}))
	if hasStatus(err, http.StatusConflict) {
		return nil, ErrNameTaken
	}

	return hu, err
}

func (b *Backend) RenameUser(ctx context.Context, id, name string) error {
	err := check(b.v0.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{Name: &name}))
	if hasStatus(err, http.StatusConflict) {
		return ErrNameTaken
	}

	return err
}

func (b *Backend) DeleteUser(ctx context.Context, id string) error {
	return check(b.v0.DeleteUserWithResponse(ctx, id, &api.DeleteUserParams{WithNodes: new(true)}))
}

func (b *Backend) ClearUserProfile(ctx context.Context, id string) error {
	return check(b.v0.UpdateUserWithResponse(ctx, id, api.UpdateUserBody{DisplayName: new(""), Email: new(""), ProfilePicUrl: new("")}))
}
