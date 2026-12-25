package backend

import (
	"context"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) CreateKey(ctx context.Context, body api.CreateAuthKeyBody) (string, error) {
	key, err := value(b.v0.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) FetchKeys(ctx context.Context, userID string) ([]api.AuthKey, error) {
	return b.v0.ListAuthKeysAll(ctx, &api.ListAuthKeysParams{User: orNil(userID)})
}

func (b *Backend) FetchKey(ctx context.Context, id string) (*api.AuthKey, error) {
	return value(b.v0.GetAuthKeyWithResponse(ctx, id))
}

func (b *Backend) DeleteKey(ctx context.Context, id string) error {
	return empty(b.v0.DeleteAuthKeyWithResponse(ctx, id))
}

func (b *Backend) CreateAPIKey(ctx context.Context, userID string, expiry *time.Time) (string, error) {
	key, err := value(b.v0.CreateAPIKeyWithResponse(ctx, api.CreateAPIKeyBody{Expiry: expiry, UserId: &userID}))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) FetchAPIKeys(ctx context.Context, userID string) ([]api.APIKey, error) {
	return b.v0.ListAPIKeysAll(ctx, &api.ListAPIKeysParams{User: &userID})
}

func (b *Backend) DeleteAPIKey(ctx context.Context, id string) error {
	return empty(b.v0.DeleteAPIKeyWithResponse(ctx, id))
}
