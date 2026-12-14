package hs

import (
	"context"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) FetchKeys(ctx context.Context, userID string) ([]api.AuthKey, error) {
	return h.Client.ListAuthKeysAll(ctx, &api.ListAuthKeysParams{User: orNil(userID), PageSize: new(pageSize)})
}

func (h *Headscale) FetchKey(ctx context.Context, id string) (*api.AuthKey, error) {
	return Value(h.Client.GetAuthKeyWithResponse(ctx, id))
}

func (h *Headscale) CreateKey(ctx context.Context, opts KeyOptions) (string, error) {
	body := api.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(opts.Expiry)),
		Description: orNil(opts.Description),
		Preapproved: &opts.Preapproved,
		Ephemeral:   &opts.Ephemeral,
		Reusable:    &opts.Reusable,
	}

	if opts.UserID != "" {
		body.UserId = &opts.UserID
	}

	if len(opts.Tags) > 0 {
		body.Tags = &opts.Tags
	}

	key, err := Value(h.Client.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (h *Headscale) DeleteKey(ctx context.Context, id string) error {
	return Empty(h.Client.DeleteAuthKeyWithResponse(ctx, id))
}

func (h *Headscale) JoinCommand(key string) string {
	return "tailscale up --login-server " + h.Config.ServerURL + " --authkey " + key
}
