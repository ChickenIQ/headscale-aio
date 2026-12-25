package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"log"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func RunSetup(ctx context.Context, addr string, h *backend.Backend) error {
	s, err := newServer(ctx, h)
	if err != nil {
		return err
	}

	s.setupToken = rand.Text()
	log.Printf("no admin yet, set up with token %s", s.setupToken)

	limit := rateLimit(h.Config())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ui/app.css", page.ServeCSS)

	mux.Handle("/", h.HTTPHandler())
	mux.Handle("GET /{$}", http.RedirectHandler("/ui/setup", http.StatusFound))
	mux.Handle("GET /ui/", http.RedirectHandler("/ui/setup", http.StatusFound))

	mux.Handle("GET /ui/setup", limit(s.wrap(backend.None, s.setupPage)))
	mux.Handle("POST /ui/setup", limit(s.wrap(backend.None, s.setup)))

	return serve(ctx, addr, mux)
}

func (s *server) setupPage(w http.ResponseWriter, r *http.Request) error {
	return render(w, r, page.Setup())
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	given := strings.TrimSpace(r.FormValue("token"))
	if subtle.ConstantTimeCompare([]byte(given), []byte(s.setupToken)) != 1 {
		return errToken
	}

	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	if s.hs.HasAdmin() {
		return errNotFound
	}

	data, err := s.hs.ReadConfig()
	if err != nil {
		return err
	}

	data, err = common.PatchHuJson(data, "/server_url", strings.TrimSpace(r.FormValue("server_url")))
	if err != nil {
		return err
	}

	if err := s.hs.WriteConfig(data); err != nil {
		return err
	}

	a, token, err := s.hs.CreateAccount(r.Context(), strings.TrimSpace(r.FormValue("name")), backend.Admin)
	if err != nil {
		return err
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	defer restart()
	return render(w, r, page.Secret(token))
}
