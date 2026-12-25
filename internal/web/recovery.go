package web

import (
	"context"
	"log"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func RunRecovery(ctx context.Context, addr string, h *backend.Backend, failure error) error {
	if !h.HasAdmin() {
		return failure
	}

	s, err := newServer(ctx, h)
	if err != nil {
		return err
	}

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
			data, err := read()
			if err != nil {
				return err
			}

			if common.Hash(data) != r.FormValue("version") {
				return errChanged
			}

			if err := write(r.FormValue("data")); err != nil {
				return err
			}
			defer restart()

			return render(w, r, page.Restarting())
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ui/app.css", page.ServeCSS)

	mux.Handle("GET /", http.RedirectHandler("/ui/recovery/config", http.StatusFound))

	mux.Handle("POST /ui/login", s.wrap(backend.None, s.login))
	mux.Handle("GET /ui/login", s.wrap(backend.None, s.loginPage))
	mux.Handle("POST /ui/logout", s.wrap(backend.Viewer, s.logout))

	mux.Handle("GET /ui/recovery/config", s.wrap(backend.Viewer, recoveryPage("Config", h.ReadConfig)))
	mux.Handle("POST /ui/recovery/config", s.wrap(backend.Admin, fix(h.ReadConfig, h.WriteConfig)))
	mux.Handle("GET /ui/recovery/policy", s.wrap(backend.Viewer, recoveryPage("Policy", h.ReadPolicy)))
	mux.Handle("POST /ui/recovery/policy", s.wrap(backend.Admin, fix(h.ReadPolicy, func(data string) error { return h.WritePolicy(ctx, data) })))

	log.Printf("recovery mode: %v", failure)
	return serve(ctx, addr, mux)
}
