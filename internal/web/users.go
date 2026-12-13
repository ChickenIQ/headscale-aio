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

	return s.render(w, r, http.StatusOK, ui.Users(users))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, ok := s.ac.FetchAccount(r.PathValue("id"))
	if !ok {
		return errNotFound
	}

	return s.render(w, r, http.StatusOK, ui.User(u))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := accounts.Role(r.FormValue("role"))

	u, token, err := s.ac.CreateAccount(r.Context(), name, role)
	if err != nil {
		return err
	}

	return s.usersPage(w, withMessages(r,
		ui.Message{Text: "User " + u.Name + " created"},
		ui.Message{Text: token, Type: ui.MessageSecret},
	))
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.ac.RenameAccount(r.Context(), id, strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/users/"+id, "User renamed")
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.ac.SetRole(id, accounts.Role(r.FormValue("role"))); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/users/"+id, "Role updated")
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

	return s.userPage(w, withMessages(r,
		ui.Message{Text: "New token created"},
		ui.Message{Text: token, Type: ui.MessageSecret},
	))
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.ac.DeleteAccount(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/users", "User deleted")
}
