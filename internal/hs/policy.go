package hs

import (
	"cmp"
	"context"
	"errors"
	"os"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/offline"
	policyv2 "github.com/juanfont/headscale/hscontrol/policy/v2"
)

func (h *Headscale) FetchPolicy(ctx context.Context) (string, string, error) {
	res, err := h.Client.GetPolicyWithResponse(ctx)
	p, err := value(res, err)
	if err != nil {
		return "", "", err
	}

	return cmp.Or(p.Policy, "{}"), res.Headers200.ETag, nil
}

func (h *Headscale) SavePolicy(ctx context.Context, policy, etag string) error {
	return check(h.Client.SetPolicyWithResponse(ctx, &api.SetPolicyParams{IfMatch: orNil(etag)}, api.SetPolicyBody{Policy: format(policy)}))
}

func (h *Headscale) FetchOfflinePolicy(ctx context.Context) (string, error) {
	db, err := h.openOffline(ctx, false)
	if err != nil {
		return "", err
	}
	defer db.Close()

	p, err := db.Policy()
	return p.Data, err
}

func (h *Headscale) OfflinePolicyRefused(ctx context.Context) bool {
	db, err := h.openOffline(ctx, false)
	if err != nil {
		return false
	}
	defer db.Close()

	p, err := db.Policy()
	if err != nil || p.Data == "" {
		return false
	}

	err = db.CheckPolicy([]byte(p.Data))
	_, refused := errors.AsType[*offline.RefusedError](err)
	_, testsOnly := errors.AsType[*policyv2.TestsFailedError](err)

	return refused && !testsOnly
}

func (h *Headscale) SaveOfflinePolicy(ctx context.Context, policy string) error {
	db, err := h.openOffline(ctx, true)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.SetPolicy([]byte(format(policy)))
	return err
}

func (h *Headscale) openOffline(ctx context.Context, write bool) (*offline.DB, error) {
	return offline.Open(ctx, h.ConfigPath, append(os.Environ(), "HEADSCALE_POLICY_MODE=database"), write)
}
