package hs

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/juanfont/headscale/client"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
)

func New(ctx context.Context, cfgPath string) (*Headscale, error) {
	if ext := filepath.Ext(cfgPath); ext != ".hujson" && ext != ".json" {
		return nil, errors.New("the config must be a .hujson or .json file")
	}

	cfg, err := config.Load(cfgPath, true, os.Environ())
	if err != nil {
		return nil, configError(err)
	}

	if cfg.Config.Policy.Mode != types.PolicyModeDB {
		log.Print("policy.mode file ignored: only database is supported")
		cfg.Config.Policy.Mode = types.PolicyModeDB
	}

	cfg.Config.Addr = "127.0.0.1:0"

	if cfg.Config.ServerURL == "" {
		log.Printf("server_url not set: using %s until setup sets it", PlaceholderURL)
		cfg.Config.ServerURL = PlaceholderURL
	}

	app, err := hscontrol.NewHeadscale(ctx, cfg.Config)
	if err != nil {
		return nil, err
	}

	c, err := client.New(client.Options{Socket: cfg.Config.UnixSocket})
	if err != nil {
		return nil, err
	}

	return &Headscale{app: app, Config: cfg.Config, ConfigPath: cfg.File, Client: c}, nil
}

func (h *Headscale) Serve(ctx context.Context) error { return h.app.Serve(ctx) }

func (h *Headscale) HTTPHandler() http.Handler { return h.app.HTTPHandler() }
