package web

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.hs.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, page.Users(users))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, err := s.hs.FetchUser(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	if u.Role != auth.Admin {
		return render(w, r, page.User(u, nil))
	}

	apiKeys, err := s.hs.FetchAPIKeys(r.Context(), u.ID)
	if err != nil {
		return err
	}

	return render(w, r, page.User(u, apiKeys))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := auth.Role(r.FormValue("role"))
	if !currentUser(r).CanManageRole(role) {
		return errDenied
	}

	_, token, err := s.hs.CreateUser(r.Context(), name, role)
	if err != nil {
		return err
	}

	return render(w, r, page.Secret(token))
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameUser(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	id, role := r.PathValue("id"), auth.Role(r.FormValue("role"))
	if !currentUser(r).CanManageRole(role) {
		return errDenied
	}

	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	// API keys have full access, so only admins may have them
	if role != auth.Admin {
		keys, err := s.hs.FetchAPIKeys(r.Context(), id)
		if err != nil {
			return err
		}

		if slices.ContainsFunc(keys, func(k api.APIKey) bool { return k.State == api.APIKeyStateValid }) {
			return fmt.Errorf("%w: revoke their API keys first", errDenied)
		}
	}

	if err := s.auth.SetRole(id, role); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) newToken(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	token, err := s.auth.NewToken(id)
	if err != nil {
		return err
	}

	if id == currentUser(r).ID {
		if err := s.auth.Renew(r.Context(), common.Hash(token)); err != nil {
			return err
		}
	}

	return render(w, r, page.Secret(token))
}

func (s *server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	id := r.PathValue("id")
	a, err := s.auth.Find(id)
	if err != nil {
		return err
	}

	if a.Role != auth.Admin {
		return errDenied
	}

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	key, err := s.hs.CreateAPIKey(r.Context(), id, expiry)
	if err != nil {
		return err
	}

	return render(w, r, page.Secret(key))
}

func (s *server) revokeAPIKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteAPIKey(r.Context(), r.PathValue("key")); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteUser(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/users")
}
