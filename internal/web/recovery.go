package web

import (
	"context"
	"log"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/go-chi/chi/v5"
)

func RunRecovery(ctx context.Context, addr string, h *backend.Backend, a *auth.Store, failure error) error {
	if !a.HasAdmin() {
		return failure
	}

	s := &server{auth: a, hs: h}

	recoveryPage := func(title string, read func() (string, error)) handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			if !currentUser(r).IsAdmin() {
				return render(w, r, page.Unavailable())
			}

			data, err := read()
			if err != nil {
				return err
			}

			return render(w, r, page.Recovery(title, data, failure.Error()))
		}
	}

	fix := func(write func(string) error) handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			if err := write(r.FormValue("data")); err != nil {
				return err
			}
			defer common.Restart()

			return render(w, r, page.Restarting())
		}
	}

	r := newRouter(a)

	r.Use(sessionLoader(func(ctx context.Context) (auth.User, error) {
		acc, err := a.FromSession(ctx)
		return auth.User{Account: acc}, err
	}))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/recovery/config"))
		r.Get("/login", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, page.Login()) }))
		r.Post("/login", handle(s.login))

		r.Group(func(r chi.Router) {
			r.Use(roleChecker(auth.Viewer))
			r.Post("/logout", handle(s.logout))

			r.Route("/recovery", func(r chi.Router) {
				r.Get("/config", handle(recoveryPage("Config", h.ReadConfig)))
				r.Get("/policy", handle(recoveryPage("Policy", h.ReadPolicy)))

				r.Group(func(r chi.Router) {
					r.Use(roleChecker(auth.Admin))
					r.Put("/config", handle(fix(h.WriteConfig)))
					r.Put("/policy", handle(fix(func(data string) error { return h.WritePolicy(ctx, data) })))
				})
			})
		})
	})

	m := newMux(r)
	m.Handle("/", redirectTo("/aio/recovery/config"))
	log.Printf("recovery mode: %v", failure)

	return serve(ctx, addr, m)
}
