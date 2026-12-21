package web

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"strings"
	"sync"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

var (
	setupToken = rand.Text()
	setupMu    sync.Mutex
)

func (s *server) isSetupToken(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), []byte(setupToken)) == 1 && !s.ac.HasAdmin()
}

func (s *server) startSetup(w http.ResponseWriter, r *http.Request) error {
	if err := s.renewSession(r.Context(), "setup", true); err != nil {
		return err
	}

	return redirect(w, r, "/ui/setup")
}

func (s *server) setupPage(w http.ResponseWriter, r *http.Request) error {
	if !s.setupAllowed(r) {
		return redirect(w, r, "/ui/")
	}

	serverURL := s.hs.Config.ServerURL
	if serverURL == hs.PlaceholderURL {
		serverURL = ""
	}

	return render(w, r, ui.Setup(serverURL))
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	setupMu.Lock()
	defer setupMu.Unlock()

	if !s.setupAllowed(r) {
		return errNotFound
	}

	if err := s.hs.SetServerURL(strings.TrimSpace(r.FormValue("server_url"))); err != nil {
		return err
	}

	a, token, err := s.ac.CreateAccount(r.Context(), strings.TrimSpace(r.FormValue("name")), accounts.Admin)
	if err != nil {
		return err
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	defer s.restart()
	return render(w, r, ui.Secret(token))
}

func (s *server) setupAllowed(r *http.Request) bool {
	return s.sm.GetBool(r.Context(), "setup") && !s.ac.HasAdmin()
}
