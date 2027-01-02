package backend

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/store"
	"github.com/juanfont/headscale/client"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
)

func New(ctx context.Context, st *store.Store, a *auth.Auth) (*Backend, error) {
	b := &Backend{store: st, auth: a, ready: make(chan struct{}), stopped: make(chan struct{})}

	var err error
	if b.config, err = st.LoadConfig(); err != nil {
		return nil, err
	}

	hscontrol.UseLogConfig(b.config, os.Stderr)
	if b.hs, err = hscontrol.NewHeadscale(ctx, b.config); err != nil {
		return nil, err
	}

	if b.v0, err = client.New(client.Options{Socket: b.config.UnixSocket}); err != nil {
		return nil, err
	}

	if b.v2, err = v2.NewClientWithResponses("http://headscale", v2.WithHTTPClient(&http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			if err := b.waitReady(ctx); err != nil {
				return nil, err
			}

			return new(net.Dialer).DialContext(ctx, "unix", b.config.UnixSocket)
		},
	}})); err != nil {
		return nil, err
	}

	return b, nil
}

func (b *Backend) Serve(ctx context.Context) error {
	defer close(b.stopped)

	go func() {
		for {
			rec := httptest.NewRecorder()
			b.hs.ReadyHandler(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
			if rec.Code == http.StatusOK {
				close(b.ready)
				return
			}

			select {
			case <-b.stopped:
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}()

	return b.hs.Serve(ctx)
}

func (b *Backend) HTTPHandler() http.Handler {
	handler := b.hs.HTTPHandler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := b.waitReady(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}

		handler.ServeHTTP(w, r)
	})
}

func (b *Backend) Store() *store.Store {
	return b.store
}

func (b *Backend) Auth() *auth.Auth {
	return b.auth
}
