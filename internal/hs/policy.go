package hs

import (
	"context"
	"os"
	"path/filepath"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	policyv2 "github.com/juanfont/headscale/hscontrol/policy/v2"
	"tailscale.com/atomicfile"
)

func (h *Headscale) ReadPolicy() (string, error) {
	data, err := os.ReadFile(filepath.Join(h.dir, "policy.hujson"))
	return string(data), err
}

func (h *Headscale) WritePolicy(ctx context.Context, data string) error {
	err := policyv2.CheckPolicy([]byte(data))
	if h.v0 != nil {
		err = check(h.v0.SetPolicyWithResponse(ctx, &v0.SetPolicyParams{DryRun: new(true)}, v0.SetPolicyBody{Policy: data}))
	}

	if err != nil {
		return err
	}

	return atomicfile.WriteFile(filepath.Join(h.dir, "policy.hujson"), []byte(formatHuJson(data)), 0o600)
}
