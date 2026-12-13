package web

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

var setupToken = rand.Text()

func (s *server) isSetupToken(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), []byte(setupToken)) == 1 && !s.ac.HasAdmin()
}

func (s *server) startSetup(w http.ResponseWriter, r *http.Request) error {
	if err := s.renewSession(r.Context(), "setup", true); err != nil {
		return err
	}

	http.Redirect(w, r, "/ui/setup", http.StatusSeeOther)
	return nil
}

func (s *server) setupPage(w http.ResponseWriter, r *http.Request) error {
	if !s.setupAllowed(r) {
		return errNotFound
	}

	serverURL := s.hs.Config.ServerURL
	if serverURL == hs.PlaceholderURL {
		serverURL = ""
	}

	return s.render(w, r, http.StatusOK, ui.Setup(serverURL))
}

func (s *server) setup(w http.ResponseWriter, r *http.Request) error {
	if !s.setupAllowed(r) {
		return errNotFound
	}

	if err := s.hs.SetServerURL(strings.TrimSpace(r.FormValue("server_url"))); err != nil {
		return err
	}
	defer s.restart()

	a, token, err := s.ac.CreateAccount(r.Context(), strings.TrimSpace(r.FormValue("name")), accounts.Admin)
	if err != nil {
		return err
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	r = r.WithContext(accounts.WithAccount(r.Context(), a))
	return s.usersPage(w, withMessages(r,
		ui.Message{Text: "Admin " + a.Name + " created"},
		ui.Message{Text: token, Type: ui.MessageSecret},
	))
}

func (s *server) setupAllowed(r *http.Request) bool {
	return s.sm.GetBool(r.Context(), "setup") && !s.ac.HasAdmin()
}
