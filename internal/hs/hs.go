package hs

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/chickeniq/headscale-aio/internal/store"
	"github.com/juanfont/headscale/client"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

func New(ctx context.Context, st *store.Store) (*Headscale, error) {
	h := &Headscale{Store: st, ready: make(chan struct{}), stopped: make(chan struct{})}

	var err error
	if h.config, err = st.LoadConfig(); err != nil {
		return nil, err
	}

	if h.hs, err = hscontrol.NewHeadscale(ctx, h.config); err != nil {
		return nil, err
	}

	if h.v0, err = client.New(client.Options{Socket: h.config.UnixSocket}); err != nil {
		return nil, err
	}

	if h.v2, err = v2.NewClientWithResponses("http://headscale", v2.WithHTTPClient(&http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			if err := h.waitReady(ctx); err != nil {
				return nil, err
			}

			return new(net.Dialer).DialContext(ctx, "unix", h.config.UnixSocket)
		},
	}})); err != nil {
		return nil, err
	}

	return h, nil
}

func (h *Headscale) Serve(ctx context.Context) error {
	defer close(h.stopped)

	go func() {
		for {
			rec := httptest.NewRecorder()
			h.hs.ReadyHandler(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if rec.Code == http.StatusOK {
				close(h.ready)
				return
			}

			select {
			case <-h.stopped:
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}()

	return h.hs.Serve(ctx)
}

func (h *Headscale) HTTPHandler() http.Handler {
	handler := h.hs.HTTPHandler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h.waitReady(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		handler.ServeHTTP(w, r)
	})
}

func (h *Headscale) waitReady(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-h.stopped:
		return errors.New("headscale stopped")
	case <-h.ready:
		return nil
	}
}

func (h *Headscale) WritePolicy(ctx context.Context, data string) error {
	if err := check(h.v0.SetPolicyWithResponse(ctx, &v0.SetPolicyParams{DryRun: new(true)}, v0.SetPolicyBody{Policy: data})); err != nil {
		return err
	}

	return h.Store.WritePolicy(data)
}

func (h *Headscale) RunningConfig() types.Config {
	return *h.config
}
