package web

import (
	"context"
	"log"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
)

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

	return serve(ctx, addr, m)
}
