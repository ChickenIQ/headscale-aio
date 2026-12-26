package backend

import (
	"context"
	"slices"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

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

func (b *Backend) FetchAllAPIKeys(ctx context.Context) ([]api.APIKey, error) {
	return b.v0.ListAPIKeysAll(ctx, nil)
}

func (b *Backend) DeleteAPIKey(ctx context.Context, id string) error {
	return empty(b.v0.DeleteAPIKeyWithResponse(ctx, id))
}

func (b *Backend) CreateKey(ctx context.Context, body api.CreateAuthKeyBody) (string, error) {
	key, err := value(b.v0.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (b *Backend) FetchKeys(ctx context.Context) ([]api.AuthKey, error) {
	keys, err := b.v0.ListAuthKeysAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(keys, func(k api.AuthKey) bool { return k.Description == InternalKeyDescription }), nil
}

func (b *Backend) FetchKey(ctx context.Context, id string) (*api.AuthKey, error) {
	k, err := value(b.v0.GetAuthKeyWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if k.Description == InternalKeyDescription {
		return nil, ErrNotFound
	}

	return k, nil
}

func (b *Backend) DeleteKey(ctx context.Context, id string) error {
	return empty(b.v0.DeleteAuthKeyWithResponse(ctx, id))
}

func (b *Backend) CreateInternalKey(ctx context.Context, userID string) (string, error) {
	keys, err := b.v0.ListAuthKeysAll(ctx, &api.ListAuthKeysParams{User: &userID})
	if err != nil {
		return "", err
	}

	internal := map[string]bool{}
	for _, k := range keys {
		if k.Description != InternalKeyDescription {
			continue
		}

		internal[k.Id] = true
		if k.State == api.AuthKeyStateValid {
			continue
		}

		if err := b.DeleteKey(ctx, k.Id); err != nil {
			return "", err
		}
	}

	nodes, err := b.FetchNodes(ctx)
	if err != nil {
		return "", err
	}

	for _, n := range nodes {
		if !internal[n.AuthKeyId.GetOrEmpty()] || n.ConnectedToControl {
			continue
		}

		if err := b.DeleteNode(ctx, n.Id); err != nil {
			return "", err
		}
	}

	return b.CreateKey(ctx, api.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(5 * time.Minute)),
		Description: new(InternalKeyDescription),
		UserId:      new(userID),
		Ephemeral:   new(true),
		Preapproved: new(true),
	})
}
