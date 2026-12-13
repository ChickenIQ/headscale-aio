package hs

import (
	"context"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (h *Headscale) FetchPolicy(ctx context.Context) (string, error) {
	p, err := Value(h.Client.GetPolicyWithResponse(ctx))
	if err != nil {
		return "", err
	}

	return p.Policy, nil
}

func (h *Headscale) SavePolicy(ctx context.Context, policy string) error {
	return Err(h.Client.SetPolicyWithResponse(ctx, nil, api.SetPolicyBody{Policy: format(policy)}))
}
