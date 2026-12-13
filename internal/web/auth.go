package web

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) wrap(minRole accounts.Role, handle handler) http.Handler {
	return http.NewCrossOriginProtection().Handler(s.sm.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r, ok := s.authorize(w, r, minRole)
		if !ok {
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := handle(w, r); err != nil {
			s.handleError(w, r, err)
		}
	})))
}

func (s *server) authorize(w http.ResponseWriter, r *http.Request, minRole accounts.Role) (*http.Request, bool) {
	if minRole == accounts.None {
		return r, true
	}

	acc, ok := s.ac.FromHash(s.sm.GetString(r.Context(), "hash"))
	if !ok {
		target := "/ui/login"
		if r.Method == http.MethodGet {
			target += "?next=" + url.QueryEscape(r.URL.RequestURI())
		}

		http.Redirect(w, r, target, http.StatusSeeOther)
		return r, false
	}

	r = r.WithContext(accounts.WithAccount(r.Context(), acc))
	if !acc.Role.AtLeast(minRole) {
		s.handleError(w, r, errDenied)
		return r, false
	}

	return r, true
}

func (s *server) requireNodeManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if !currentAccount(r).CanManage(n.Owner) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) loginPage(w http.ResponseWriter, r *http.Request) error {
	return s.render(w, r, http.StatusOK, ui.Login())
}

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	token := strings.TrimSpace(r.FormValue("token"))
	if s.isSetupToken(token) {
		return s.startSetup(w, r)
	}

	a, ok := s.ac.Login(token)
	if !ok {
		return s.render(w, withMessages(r, errMessage(errToken)), http.StatusUnauthorized, ui.Login())
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	next := r.URL.Query().Get("next")
	if !strings.HasPrefix(next, "/ui/") {
		next = "/ui/nodes"
	}

	http.Redirect(w, r, next, http.StatusSeeOther)
	return nil
}

func (s *server) renewSession(ctx context.Context, key string, value any) error {
	if err := s.sm.RenewToken(ctx); err != nil {
		return err
	}

	s.sm.Put(ctx, key, value)
	return nil
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.sm.Destroy(r.Context()); err != nil {
		return err
	}

	http.Redirect(w, r, "/ui/login", http.StatusSeeOther)
	return nil
}

func currentAccount(r *http.Request) accounts.Account {
	return accounts.FromContext(r.Context())
}
