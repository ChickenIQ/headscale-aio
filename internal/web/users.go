package web

import (
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.ac.FetchAccounts()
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

	return render(w, r, ui.Users(users, counts))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, ok := s.ac.FetchAccount(r.PathValue("id"))
	if !ok {
		return errNotFound
	}

	return render(w, r, ui.User(u))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := accounts.Role(r.FormValue("role"))

	_, token, err := s.ac.CreateAccount(r.Context(), name, role)
	if err != nil {
		return err
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.ac.RenameAccount(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	if err := s.ac.SetRole(r.PathValue("id"), accounts.Role(r.FormValue("role"))); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) newToken(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	token, hash, err := s.ac.NewToken(id)
	if err != nil {
		return err
	}

	if id == currentAccount(r).UserID {
		s.sm.Put(r.Context(), "hash", hash)
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.ac.DeleteAccount(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/ui/users")
}
