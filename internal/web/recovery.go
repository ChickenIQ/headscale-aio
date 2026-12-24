package web

import (
	"context"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/chickeniq/headscale-aio/internal/store"
	"gorm.io/gorm"
)

func Recovery(ctx context.Context, cfgPath string, db *gorm.DB, restart func(), failure error) (*http.ServeMux, error) {
	h := &backend.Backend{ConfigPath: cfgPath}
	s, err := newServer(ctx, h, db, restart)
	if err != nil {
		return nil, err
	}

	if !s.ac.HasAdmin() {
		return nil, failure
	}

	title := "Config"
	fetch := func(context.Context) (string, error) { return h.FetchConfig() }
	save := func(_ context.Context, data string) error { return h.SaveConfig(data) }
	if h.CheckConfig() == nil && h.OfflinePolicyRefused(ctx) {
		title, fetch, save = "Policy", h.FetchOfflinePolicy, h.SaveOfflinePolicy
	}

	recoveryPage := func(w http.ResponseWriter, r *http.Request) error {
		if !currentAccount(r).IsAdmin() {
			return render(w, r, page.Unavailable())
		}

		data, err := fetch(r.Context())
		if err != nil {
			return err
		}

		return render(w, r, page.Recovery(title, data, version(data), failure.Error()))
	}

	fix := func(w http.ResponseWriter, r *http.Request) error {
		data, err := fetch(r.Context())
		if err != nil {
			return err
		}

		if version(data) != r.FormValue("version") {
			return errChanged
		}

		if err := save(r.Context(), r.FormValue("data")); err != nil {
			return err
		}
		defer s.restart()

		return render(w, r, page.Restarting())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ui/app.css", page.ServeCSS)

	mux.Handle("GET /", http.RedirectHandler("/ui/recovery", http.StatusFound))

	mux.Handle("POST /ui/login", s.wrap(store.None, s.login))
	mux.Handle("GET /ui/login", s.wrap(store.None, s.loginPage))
	mux.Handle("POST /ui/logout", s.wrap(store.Viewer, s.logout))

	mux.Handle("GET /ui/recovery", s.wrap(store.Viewer, recoveryPage))
	mux.Handle("POST /ui/recovery", s.wrap(store.Admin, fix))

	return mux, nil
}
