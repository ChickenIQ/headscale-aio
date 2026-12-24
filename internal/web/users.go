package web

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.hs.FetchAccounts()
	if err != nil {
		return err
	}

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	counts := map[string]int{}
	for _, n := range nodes {
		if u, err := n.Owner.GetOrEmpty().User.Get(); err == nil {
			counts[u.Id]++
		}
	}

	return render(w, r, page.Users(users, counts))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, ok := s.hs.FetchAccount(r.PathValue("id"))
	if !ok {
		return errNotFound
	}

	if u.Role != backend.Admin {
		return render(w, r, page.User(u, nil))
	}

	apiKeys, err := s.hs.FetchAPIKeys(r.Context(), u.UserID)
	if err != nil {
		return err
	}

	return render(w, r, page.User(u, apiKeys))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := backend.Role(r.FormValue("role"))
	if !currentAccount(r).CanManageRole(role) {
		return errDenied
	}

	_, token, err := s.hs.CreateAccount(r.Context(), name, role)
	if err != nil {
		return err
	}

	return render(w, r, page.Secret(token))
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameAccount(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	id, role := r.PathValue("id"), backend.Role(r.FormValue("role"))
	if !currentAccount(r).CanManageRole(role) {
		return errDenied
	}

	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	// API keys have full access, so only admins may have them
	if role != backend.Admin {
		keys, err := s.hs.FetchAPIKeys(r.Context(), id)
		if err != nil {
			return err
		}

		if slices.ContainsFunc(keys, func(k api.APIKey) bool { return k.State == api.APIKeyStateValid }) {
			return fmt.Errorf("%w: revoke their API keys first", errDenied)
		}
	}

	if err := s.hs.SetRole(id, role); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) newToken(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	token, hash, err := s.hs.NewToken(id)
	if err != nil {
		return err
	}

	if id == currentAccount(r).UserID {
		if err := s.renewSession(r.Context(), "hash", hash); err != nil {
			return err
		}
	}

	return render(w, r, page.Secret(token))
}

func (s *server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	u, ok := s.hs.FetchAccount(r.PathValue("id"))
	if !ok {
		return errNotFound
	}

	if u.Role != backend.Admin {
		return errDenied
	}

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	key, err := s.hs.CreateAPIKey(r.Context(), u.UserID, expiry)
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
	if err := s.hs.DeleteAccount(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/ui/users")
}
