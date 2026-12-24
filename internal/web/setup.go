package web

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/chickeniq/headscale-aio/internal/store"
)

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

	if s.ac.HasAdmin() {
		return errNotFound
	}

	if err := s.hs.SetServerURL(strings.TrimSpace(r.FormValue("server_url"))); err != nil {
		return err
	}

	a, token, err := s.ac.CreateAccount(r.Context(), strings.TrimSpace(r.FormValue("name")), store.Admin)
	if err != nil {
		return err
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	defer s.restart()
	return render(w, r, page.Secret(token))
}
