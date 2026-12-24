package backend

import (
	"context"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (b *Backend) FetchKeys(ctx context.Context, userID string) ([]api.AuthKey, error) {
	return b.Client.ListAuthKeysAll(ctx, &api.ListAuthKeysParams{User: orNil(userID)})
}

func (b *Backend) FetchKey(ctx context.Context, id string) (*api.AuthKey, error) {
	return value(b.Client.GetAuthKeyWithResponse(ctx, id))
}

func (b *Backend) CreateKey(ctx context.Context, body api.CreateAuthKeyBody) (string, error) {
	key, err := value(b.Client.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) DeleteKey(ctx context.Context, id string) error {
	return empty(b.Client.DeleteAuthKeyWithResponse(ctx, id))
}

func (b *Backend) CreateAPIKey(ctx context.Context, userID string, expiry *time.Time) (string, error) {
	key, err := value(b.Client.CreateAPIKeyWithResponse(ctx, api.CreateAPIKeyBody{Expiry: expiry, UserId: &userID}))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) FetchAPIKeys(ctx context.Context, userID string) ([]api.APIKey, error) {
	return b.Client.ListAPIKeysAll(ctx, &api.ListAPIKeysParams{User: &userID})
}

func (b *Backend) DeleteAPIKey(ctx context.Context, id string) error {
	return empty(b.Client.DeleteAPIKeyWithResponse(ctx, id))
}
