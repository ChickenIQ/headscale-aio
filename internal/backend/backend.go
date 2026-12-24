package backend

import (
	"context"
	"net"
	"net/http"
	"os"

	"github.com/juanfont/headscale/client"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/config"
	"gorm.io/gorm"
)

func New(ctx context.Context, cfgPath string, db *gorm.DB) (*Backend, error) {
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

	b := &Backend{app: app, Config: cfg.Config, ConfigPath: cfg.File, Client: c, V2: v2, db: db}
	return b, db.AutoMigrate(&Account{})
}

func Offline(cfgPath string, db *gorm.DB) (*Backend, error) {
	return &Backend{ConfigPath: cfgPath, db: db}, db.AutoMigrate(&Account{})
}

func (b *Backend) Serve(ctx context.Context) error {
	return b.app.Serve(ctx)
}

func (b *Backend) HTTPHandler() http.Handler {
	return b.app.HTTPHandler()
}
