package hs

import (
	"context"
	"net/http"
	"slices"
	"time"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) CreateAPIKey(ctx context.Context, userID string, expiry *time.Time) (string, error) {
	key, err := value(h.v0.CreateAPIKeyWithResponse(ctx, v0.CreateAPIKeyBody{Expiry: expiry, UserId: &userID}))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (h *Headscale) FetchAPIKeys(ctx context.Context, userID string) ([]v0.APIKey, error) {
	return h.v0.ListAPIKeysAll(ctx, &v0.ListAPIKeysParams{User: &userID})
}

func (h *Headscale) FetchAllAPIKeys(ctx context.Context) ([]v0.APIKey, error) {
	return h.v0.ListAPIKeysAll(ctx, nil)
}

func (h *Headscale) DeleteAPIKey(ctx context.Context, id string) error {
	return empty(h.v0.DeleteAPIKeyWithResponse(ctx, id))
}

func (h *Headscale) CreateKey(ctx context.Context, body v0.CreateAuthKeyBody) (string, error) {
	key, err := value(h.v0.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (h *Headscale) FetchKeys(ctx context.Context) ([]v0.AuthKey, error) {
	keys, err := h.v0.ListAuthKeysAll(ctx, nil)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(keys, func(k v0.AuthKey) bool { return k.Description == InternalKeyDescription }), nil
}

func (h *Headscale) FetchKey(ctx context.Context, id string) (*v0.AuthKey, error) {
	k, err := value(h.v0.GetAuthKeyWithResponse(ctx, id))
	if err != nil {
		return nil, err
	}

	if k.Description == InternalKeyDescription {
		return nil, ErrNotFound
	}

	return k, nil
}

func (h *Headscale) DeleteKey(ctx context.Context, id string) error {
	return empty(h.v0.DeleteAuthKeyWithResponse(ctx, id))
}

func (h *Headscale) CreateInternalKey(ctx context.Context, userID string) (string, error) {
	keys, err := h.v0.ListAuthKeysAll(ctx, &v0.ListAuthKeysParams{User: &userID})
	if err != nil {
		return "", err
	}

	internal := map[string]bool{}
	for _, k := range keys {
		if k.Description != InternalKeyDescription {
			continue
		}

		internal[k.Id] = true
		if k.State == v0.AuthKeyStateValid {
			continue
		}

		if err := h.DeleteKey(ctx, k.Id); err != nil && !hasStatus(err, http.StatusNotFound) {
			return "", err
		}
	}

	nodes, err := h.FetchNodes(ctx)
	if err != nil {
		return "", err
	}

	for _, n := range nodes {
		if !internal[n.AuthKeyId.GetOrEmpty()] || n.ConnectedToControl {
			continue
		}

		if err := h.DeleteNode(ctx, n.Id); err != nil && !hasStatus(err, http.StatusNotFound) {
			return "", err
		}
	}

	return h.CreateKey(ctx, v0.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(5 * time.Minute)),
		Description: new(InternalKeyDescription),
		UserId:      new(userID),
		Ephemeral:   new(true),
		Preapproved: new(true),
	})
}
