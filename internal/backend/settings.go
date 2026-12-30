package backend

import (
	"context"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
)

func (b *Backend) ReadConfig(ctx context.Context) (string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	return b.store.ReadConfig()
}

func (b *Backend) WriteConfig(ctx context.Context, data string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	return b.store.WriteConfig(data)
}

func (b *Backend) RunningConfig() types.Config {
	return *b.config
}

func (b *Backend) ReadPolicy(ctx context.Context) (string, error) {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return "", auth.ErrDenied
	}

	return b.store.ReadPolicy()
}

func (b *Backend) WritePolicy(ctx context.Context, data string) error {
	if !auth.CurrentAccount(ctx).AtLeast(auth.Admin) {
		return auth.ErrDenied
	}

	if err := check(b.v0.SetPolicyWithResponse(ctx, &v0.SetPolicyParams{DryRun: new(true)}, v0.SetPolicyBody{Policy: data})); err != nil {
		return err
	}

	return b.store.WritePolicy(data)
}
