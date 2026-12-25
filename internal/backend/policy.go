package backend

import (
	"context"
	"os"
	"path/filepath"

	"github.com/chickeniq/headscale-aio/internal/common"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	policyv2 "github.com/juanfont/headscale/hscontrol/policy/v2"
	"tailscale.com/atomicfile"
)

func (b *Backend) ReadPolicy() (string, error) {
	data, err := os.ReadFile(filepath.Join(b.dir, "policy.hujson"))
	return string(data), err
}

func (b *Backend) WritePolicy(ctx context.Context, data string) error {
	err := policyv2.CheckPolicy([]byte(data))
	if b.v0 != nil {
		err = check(b.v0.SetPolicyWithResponse(ctx, &api.SetPolicyParams{DryRun: new(true)}, api.SetPolicyBody{Policy: data}))
	}

	if err != nil {
		return err
	}

	return atomicfile.WriteFile(filepath.Join(b.dir, "policy.hujson"), []byte(common.FormatHuJson(data)), 0o600)
}
