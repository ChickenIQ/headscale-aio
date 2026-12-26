package web

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
)

func RunSetup(ctx context.Context, addr string, h *hs.Headscale, a *auth.Store) error {
	s := &server{hs: h, auth: a}
	token := auth.NewToken()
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
			return hs.ErrNotFound
		}

		data, err := h.ReadConfig()
		if err != nil {
			return err
		}

		data, err = hs.PatchHuJson(data, "/server_url", strings.TrimSpace(r.FormValue("server_url")))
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

		defer sendRestart()
		return render(w, r, ui.Secret(secret))
	}

	r := newRouter(a)
	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/setup"))
		r.Get("/setup", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, ui.Setup()) }))
		r.Post("/setup", handle(setup))
	})

	m := newMux(r)
	m.Handle("/", h.HTTPHandler())
	m.Handle("GET /{$}", redirectTo("/aio/setup"))

	return serve(ctx, addr, m)
}

func RunRecovery(ctx context.Context, addr string, h *hs.Headscale, a *auth.Store, failure error) error {
	if !a.HasAdmin() {
		return failure
	}

	s := &server{auth: a, hs: h}

	page := func(w http.ResponseWriter, r *http.Request) error {
		if !caller(r).Can(auth.EditSettings) {
			return render(w, r, ui.Unavailable())
		}

		config, err := h.ReadConfig()
		if err != nil {
			return err
		}

		policy, err := h.ReadPolicy()
		if err != nil {
			return err
		}

		return render(w, r, ui.Recovery(failure.Error(), config, policy))
	}

	fix := func(w http.ResponseWriter, r *http.Request) error {
		if err := h.WritePolicy(r.Context(), r.FormValue("policy")); err != nil {
			return err
		}

		if err := h.WriteConfig(r.FormValue("config")); err != nil {
			return err
		}

		return restart(w, r)
	}

	r := newRouter(a)
	r.Use(sessionLoader(func(ctx context.Context) (auth.User, error) {
		acc, err := a.FromSession(ctx)
		return auth.User{Account: acc}, err
	}))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/recovery"))
		r.Post("/login", handle(s.login))
		r.Get("/login", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, ui.Login()) }))

		r.Group(func(r chi.Router) {
			r.Use(require(auth.View))
			r.Post("/logout", handle(s.logout))

			r.Get("/recovery", handle(page))
			r.With(require(auth.EditSettings)).Put("/recovery", handle(fix))
		})
	})

	m := newMux(r)
	m.Handle("/", redirectTo("/aio/recovery"))
	log.Printf("recovery mode: %v", failure)

	if data, err := h.ReadConfig(); err == nil && h.CheckConfig(data) == nil {
		log.Print("restarting in 30 seconds to try again")
		time.AfterFunc(30*time.Second, sendRestart)
	}

	return serve(ctx, addr, m)
}
