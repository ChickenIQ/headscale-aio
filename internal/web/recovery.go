package web

import (
	"context"
	"log"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func RunRecovery(ctx context.Context, addr string, h *backend.Backend, a *auth.Store, failure error) error {
	if !a.HasAdmin() {
		return failure
	}

	s := &server{auth: a, hs: h, recovery: true}

	recoveryPage := func(title string, read func() (string, error)) handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			if !currentUser(r).IsAdmin() {
				return render(w, r, page.Unavailable())
			}

			data, err := read()
			if err != nil {
				return err
			}

			return render(w, r, page.Recovery(title, data, common.Hash(data), failure.Error()))
		}
	}

	fix := func(read func() (string, error), write func(string) error) handler {
		return func(w http.ResponseWriter, r *http.Request) error {
			if err := checkVersion(r, read); err != nil {
				return err
			}

			if err := write(r.FormValue("data")); err != nil {
				return err
			}
			defer restart()

			return render(w, r, page.Restarting())
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /aio/app.css", page.ServeCSS)

	mux.Handle("GET /", http.RedirectHandler("/aio/recovery/config", http.StatusFound))

	mux.Handle("POST /aio/login", s.wrap(auth.None, s.login))
	mux.Handle("GET /aio/login", s.wrap(auth.None, s.loginPage))
	mux.Handle("POST /aio/logout", s.wrap(auth.Viewer, s.logout))

	mux.Handle("GET /aio/recovery/config", s.wrap(auth.Viewer, recoveryPage("Config", h.ReadConfig)))
	mux.Handle("POST /aio/recovery/config", s.wrap(auth.Admin, fix(h.ReadConfig, h.WriteConfig)))
	mux.Handle("GET /aio/recovery/policy", s.wrap(auth.Viewer, recoveryPage("Policy", h.ReadPolicy)))
	mux.Handle("POST /aio/recovery/policy", s.wrap(auth.Admin, fix(h.ReadPolicy, func(data string) error { return h.WritePolicy(ctx, data) })))

	log.Printf("recovery mode: %v", failure)
	return serve(ctx, addr, mux)
}
