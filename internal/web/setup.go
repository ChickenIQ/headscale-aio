package web

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/go-chi/chi/v5"
)

func RunSetup(ctx context.Context, addr string, h *backend.Backend, a *auth.Store) error {
	s := &server{hs: h, auth: a}
	token := common.NewToken()
	bar := strings.Repeat("=", 72)
	log.Printf("\n%s\n\n  No admin yet. Open /aio/setup and enter this setup token:\n\n  %s\n\n%s", bar, token, bar)

	var mu sync.Mutex
	setup := func(w http.ResponseWriter, r *http.Request) error {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(r.FormValue("token"))), []byte(token)) != 1 {
			return errToken
		}

		mu.Lock()
		defer mu.Unlock()

		if a.HasAdmin() {
			return backend.ErrNotFound
		}

		data, err := h.ReadConfig()
		if err != nil {
			return err
		}

		data, err = common.PatchHuJson(data, "/server_url", strings.TrimSpace(r.FormValue("server_url")))
		if err != nil {
			return err
		}

		if err := h.WriteConfig(data); err != nil {
			return err
		}

		acc, secret, err := s.addUser(r.Context(), strings.TrimSpace(r.FormValue("name")), auth.Admin)
		if err != nil {
			return err
		}

		if err := a.Renew(r.Context(), acc.Hash); err != nil {
			return err
		}

		defer common.Restart()
		return render(w, r, page.Secret(secret))
	}

	r := newRouter(a)
	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/setup"))
		r.Get("/setup", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, page.Setup()) }))
		r.Post("/setup", handle(setup))
	})

	m := newMux(r)
	m.Handle("/", h.HTTPHandler())
	m.Handle("GET /{$}", redirectTo("/aio/setup"))

	return serve(ctx, addr, m)
}
