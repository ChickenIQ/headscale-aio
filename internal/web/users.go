package web

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/ui"
)

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	a, err := s.formAccount(r)
	if err != nil {
		return err
	}

	if err := s.auth.Renew(r.Context(), a.Hash); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.auth.Destroy(r.Context()); err != nil {
		return err
	}

	return redirect(w, r, "/aio/login")
}

func (s *server) formAccount(r *http.Request) (auth.Account, error) {
	acc, err := s.auth.FromHash(auth.Hash(strings.TrimSpace(r.FormValue("token"))))
	if errors.Is(err, auth.ErrNoUser) {
		return auth.Account{}, errToken
	}

	return acc, err
}

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.fetchUsers(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Users(users))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, err := s.fetchUser(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	if !u.Can(auth.HaveAPIKeys) {
		return render(w, r, ui.User(u, nil))
	}

	apiKeys, err := s.hs.FetchAPIKeys(r.Context(), u.ID)
	if err != nil {
		return err
	}

	return render(w, r, ui.User(u, apiKeys))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	a, token, err := s.addUser(r.Context(), strings.TrimSpace(r.FormValue("name")), auth.Role(r.FormValue("role")))
	if err != nil {
		return err
	}

	if !a.Can(auth.LogIn) {
		return redirect(w, r, "/aio/users/"+a.ID)
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameUser(r.Context(), pathID(r), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	if err := s.auth.SetRole(pathID(r), auth.Role(r.FormValue("role"))); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) resetToken(w http.ResponseWriter, r *http.Request) error {
	id := pathID(r)
	a, err := s.auth.Find(id)
	if err != nil {
		return err
	}

	if !a.Can(auth.LogIn) {
		return errDenied
	}

	token, err := s.auth.NewToken(id)
	if err != nil {
		return err
	}

	if id == caller(r).ID {
		if err := s.auth.Renew(r.Context(), auth.Hash(token)); err != nil {
			return err
		}
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.removeUser(r.Context(), pathID(r)); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	id := pathID(r)
	a, err := s.auth.Find(id)
	if err != nil {
		return err
	}

	if !a.Can(auth.HaveAPIKeys) {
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

	return render(w, r, ui.Secret(key))
}

func (s *server) revokeAPIKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteAPIKey(r.Context(), r.PathValue("key")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/users/"+pathID(r))
}

func (s *server) fetchUsers(ctx context.Context) ([]auth.User, error) {
	accounts, err := s.auth.List()
	if err != nil {
		return nil, err
	}

	hsUsers, err := s.hs.FetchUsers(ctx)
	if err != nil {
		return nil, err
	}

	var users []auth.User
	for _, hu := range hsUsers {
		i := slices.IndexFunc(accounts, func(a auth.Account) bool { return a.ID == hu.Id })
		if i >= 0 {
			users = append(users, auth.User{Account: accounts[i], User: hu})
		}
	}

	return users, nil
}

func (s *server) fetchUser(ctx context.Context, id string) (auth.User, error) {
	a, err := s.auth.Find(id)
	if err != nil {
		return auth.User{}, err
	}

	hu, err := s.hs.FetchUser(ctx, id)
	if err != nil {
		return auth.User{}, err
	}

	return auth.User{Account: a, User: *hu}, nil
}

func (s *server) sessionUser(ctx context.Context) (auth.User, error) {
	a, err := s.auth.FromSession(ctx)
	if err != nil {
		return auth.User{}, err
	}

	return s.fetchUser(ctx, a.ID)
}

func (s *server) addUser(ctx context.Context, name string, role auth.Role) (auth.Account, string, error) {
	hu, err := s.hs.CreateUser(ctx, name)
	if err != nil {
		return auth.Account{}, "", err
	}

	return s.auth.Create(hu.Id, role)
}

func (s *server) removeUser(ctx context.Context, id string) error {
	if err := s.auth.Delete(id); err != nil {
		return err
	}

	return s.hs.DeleteUser(ctx, id)
}
