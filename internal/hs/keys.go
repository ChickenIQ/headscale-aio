package hs

import (
	"context"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) FetchKeys(ctx context.Context, userID string) ([]api.AuthKey, error) {
	return h.Client.ListAuthKeysAll(ctx, &api.ListAuthKeysParams{User: orNil(userID)})
}

func (h *Headscale) FetchKey(ctx context.Context, id string) (*api.AuthKey, error) {
	return value(h.Client.GetAuthKeyWithResponse(ctx, id))
}

func (h *Headscale) CreateKey(ctx context.Context, body api.CreateAuthKeyBody) (string, error) {
	key, err := value(h.Client.CreateAuthKeyWithResponse(ctx, body))
	if err != nil {
		return "", err
	}

	return key.Key, nil
}

func (h *Headscale) DeleteKey(ctx context.Context, id string) error {
	return empty(h.Client.DeleteAuthKeyWithResponse(ctx, id))
}

func (h *Headscale) JoinCommand(key string) string {
	return "tailscale up --login-server " + h.Config.ServerURL + " --authkey " + key
}
