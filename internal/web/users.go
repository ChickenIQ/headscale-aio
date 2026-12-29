package web

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	a, err := s.tokenUser(r)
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

func (s *server) tokenUser(r *http.Request) (auth.User, error) {
	acc, err := s.auth.FromHash(auth.Hash(strings.TrimSpace(r.FormValue("token"))))
	if errors.Is(err, auth.ErrNoUser) {
		return auth.User{}, errToken
	}

	return acc, err
}

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, accounts, err := s.fetchUsers(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Users(users, accounts))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	a, err := s.auth.Find(pathID(r))
	if err != nil {
		return err
	}

	u, err := s.hs.FetchUser(r.Context(), a.Id)
	if err != nil {
		return err
	}

	var apiKeys []v0.APIKey
	if a.Role == auth.Service {
		apiKeys, err = s.hs.FetchAPIKeys(r.Context(), a.Id)
		if err != nil {
			return err
		}
	}

	return render(w, r, ui.User(*u, a, apiKeys))
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	a, token, err := s.addUser(r.Context(), strings.TrimSpace(r.FormValue("name")), auth.Role(r.FormValue("role")))
	if err != nil {
		return err
	}

	if !a.Can(auth.LogIn) {
		return redirect(w, r, "/aio/users/"+a.Id)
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

	if id == caller(r).Id {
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

	if a.Role != auth.Service {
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

func (s *server) fetchUsers(ctx context.Context) ([]v0.User, map[string]auth.User, error) {
	list, err := s.auth.List()
	if err != nil {
		return nil, nil, err
	}

	users, err := s.hs.FetchUsers(ctx)
	if err != nil {
		return nil, nil, err
	}

	accounts := map[string]auth.User{}
	for _, a := range list {
		accounts[a.Id] = a
	}

	return slices.DeleteFunc(users, func(u v0.User) bool {
		_, ok := accounts[u.Id]
		return !ok
	}), accounts, nil
}

func (s *server) addUser(ctx context.Context, name string, role auth.Role) (auth.User, string, error) {
	hu, err := s.hs.CreateUser(ctx, name)
	if err != nil {
		return auth.User{}, "", err
	}

	return s.auth.Create(hu.Id, role)
}

func (s *server) removeUser(ctx context.Context, id string) error {
	if err := s.auth.Delete(id); err != nil {
		return err
	}

	return s.hs.DeleteUser(ctx, id)
}
