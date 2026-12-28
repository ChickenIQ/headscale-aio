package hs

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"time"

	"github.com/juanfont/headscale/client"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

func New(dataDir string) (*Headscale, error) {
	dataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}

	defaults := map[string]string{
		"config.hujson": `{"server_url": "http://127.0.0.1"}`,
		"policy.hujson": "{}",
	}

	for name, content := range defaults {
		path := filepath.Join(dataDir, name)
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		if len(bytes.TrimSpace(data)) > 0 {
			continue
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return nil, err
		}
	}

	return &Headscale{dir: dataDir}, nil
}

func (h *Headscale) Start(ctx context.Context) error {
	data, err := h.ReadConfig()
	if err != nil {
		return err
	}

	if h.config, err = h.loadConfig(data); err != nil {
		return err
	}

	if h.hs, err = hscontrol.NewHeadscale(ctx, h.config); err != nil {
		return err
	}

	if h.v0, err = client.New(client.Options{Socket: h.config.UnixSocket}); err != nil {
		return err
	}

	httpClient := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", h.config.UnixSocket)
		},
	}}

	h.v2, err = v2.NewClientWithResponses("http://headscale", v2.WithHTTPClient(httpClient))
	return err
}

func (h *Headscale) WaitReady(ctx context.Context) error {
	for {
		rec := httptest.NewRecorder()
		h.hs.ReadyHandler(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if rec.Code == http.StatusOK {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func (h *Headscale) Serve(ctx context.Context) error {
	return h.hs.Serve(ctx)
}

func (h *Headscale) HTTPHandler() http.Handler {
	return h.hs.HTTPHandler()
}

func (h *Headscale) Config() types.Config {
	return *h.config
}
