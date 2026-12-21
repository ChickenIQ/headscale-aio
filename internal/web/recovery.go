package web

import (
	"context"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
	"github.com/juanfont/headscale/hscontrol/config"
	"gorm.io/gorm"
)

func Recovery(ctx context.Context, cfgPath string, db *gorm.DB, restart func(), failure error) (*http.ServeMux, error) {
	h := &hs.Headscale{ConfigPath: cfgPath}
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

	page := func(w http.ResponseWriter, r *http.Request) error {
		if !currentAccount(r).IsAdmin() {
			return render(w, r, ui.Unavailable())
		}

		data, err := fetch(r.Context())
		if err != nil {
			return err
		}

		return render(w, r, ui.Recovery(title, data, failure.Error()))
	}

	fix := func(w http.ResponseWriter, r *http.Request) error {
		if err := save(r.Context(), r.FormValue("data")); err != nil {
			return err
		}
		defer s.restart()

		return render(w, r, ui.Restarting())
	}

	limit := rateLimit(new(config.Default()))

	mux := http.NewServeMux()
	mux.Handle("GET /", http.RedirectHandler("/ui/recovery", http.StatusFound))
	mux.Handle("GET /ui/login", limit(s.wrap(accounts.None, s.loginPage)))
	mux.Handle("POST /ui/login", limit(s.wrap(accounts.None, s.login)))
	mux.Handle("POST /ui/logout", s.wrap(accounts.Viewer, s.logout))
	mux.Handle("GET /ui/recovery", s.wrap(accounts.Viewer, page))
	mux.Handle("POST /ui/recovery", s.wrap(accounts.Admin, fix))

	return mux, nil
}
