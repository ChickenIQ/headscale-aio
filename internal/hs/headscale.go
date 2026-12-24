package hs

import (
	"context"
	"net"
	"net/http"
	"os"

	"github.com/juanfont/headscale/client"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
)

type Headscale struct {
	V2         *apiv2.ClientWithResponses
	Client     *api.ClientWithResponses
	app        *hscontrol.Headscale
	Config     *types.Config
	ConfigPath string
}

func New(ctx context.Context, cfgPath string) (*Headscale, error) {
	cfg, err := config.Load(cfgPath, true, os.Environ())
	if err != nil {
		return nil, err
	}

	overrideConfig(cfg.Config)
	app, err := hscontrol.NewHeadscale(ctx, cfg.Config)
	if err != nil {
		return nil, err
	}

	c, err := client.New(client.Options{Socket: cfg.Config.UnixSocket})
	if err != nil {
		return nil, err
	}

	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", cfg.Config.UnixSocket)
	}

	v2, err := apiv2.NewClientWithResponses("http://headscale", apiv2.WithHTTPClient(&http.Client{Transport: &http.Transport{DialContext: dial}}))
	if err != nil {
		return nil, err
	}

	return &Headscale{app: app, Config: cfg.Config, ConfigPath: cfg.File, Client: c, V2: v2}, nil
}

func (h *Headscale) Serve(ctx context.Context) error {
	return h.app.Serve(ctx)
}

func (h *Headscale) HTTPHandler() http.Handler {
	return h.app.HTTPHandler()
}
