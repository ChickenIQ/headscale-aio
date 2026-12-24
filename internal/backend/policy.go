package backend

import (
	"cmp"
	"context"
	"errors"
	"os"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/offline"
	policyv2 "github.com/juanfont/headscale/hscontrol/policy/v2"
)

func (b *Backend) FetchPolicy(ctx context.Context) (string, string, error) {
	res, err := b.Client.GetPolicyWithResponse(ctx)
	p, err := value(res, err)
	if err != nil {
		return "", "", err
	}

	return cmp.Or(p.Policy, "{}"), res.Headers200.ETag, nil
}

func (b *Backend) SavePolicy(ctx context.Context, policy, etag string) error {
	return check(b.Client.SetPolicyWithResponse(ctx, &api.SetPolicyParams{IfMatch: orNil(etag)}, api.SetPolicyBody{Policy: format(policy)}))
}

func (b *Backend) FetchOfflinePolicy(ctx context.Context) (string, error) {
	db, err := b.openOffline(ctx, false)
	if err != nil {
		return "", err
	}
	defer db.Close()

	p, err := db.Policy()
	return p.Data, err
}

func (b *Backend) OfflinePolicyRefused(ctx context.Context) bool {
	db, err := b.openOffline(ctx, false)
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

func (b *Backend) SaveOfflinePolicy(ctx context.Context, policy string) error {
	db, err := b.openOffline(ctx, true)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.SetPolicy([]byte(format(policy)))
	return err
}

func (b *Backend) openOffline(ctx context.Context, write bool) (*offline.DB, error) {
	return offline.Open(ctx, b.ConfigPath, append(os.Environ(), "HEADSCALE_POLICY_MODE=database"), write)
}
