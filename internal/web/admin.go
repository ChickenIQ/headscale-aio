package web

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) pendingPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.hs.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	accounts, err := s.auth.List()
	if err != nil {
		return err
	}

	apiKeys, err := s.hs.FetchAllAPIKeys(r.Context())
	if err != nil {
		return err
	}

	joinKeys, err := s.hs.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	roles := map[string]auth.Role{}
	for _, a := range accounts {
		roles[a.Id] = a.Role
	}

	unsupported := slices.DeleteFunc(slices.Clone(users), func(u v0.User) bool {
		return u.Email == "" && u.DisplayName == "" && u.ProfilePicUrl == "" && u.Provider == v0.UserProviderLocal
	})

	accounts = slices.DeleteFunc(accounts, func(a auth.User) bool {
		return slices.ContainsFunc(users, func(u v0.User) bool { return u.Id == a.Id })
	})

	users = slices.DeleteFunc(users, func(u v0.User) bool {
		_, ok := roles[u.Id]
		return ok
	})

	apiKeys = slices.DeleteFunc(apiKeys, func(k v0.APIKey) bool {
		owner, _ := k.Owner.GetOrEmpty().User.Get()
		return k.State != v0.APIKeyStateValid || roles[owner.Id] == auth.Service
	})

	joinKeys = slices.DeleteFunc(joinKeys, func(k v0.AuthKey) bool {
		owner := hs.OwnerID(k.Owner)
		_, ok := roles[owner]
		return k.State != v0.AuthKeyStateValid || owner == "" || ok
	})

	return render(w, r, ui.Pending(users, unsupported, accounts, joinKeys, apiKeys, roles))
}

func (s *server) createAccount(w http.ResponseWriter, r *http.Request) error {
	hu, err := s.hs.FetchUser(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	a, token, err := s.auth.Create(hu.Id, auth.Role(r.FormValue("role")))
	if err != nil {
		return err
	}

	if !a.Can(auth.LogIn) {
		return redirect(w, r, "/aio/pending")
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) clearUserProfile(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.ClearUserProfile(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) deletePendingUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.removeUser(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) recreateUser(w http.ResponseWriter, r *http.Request) error {
	hu, err := s.hs.CreateUser(r.Context(), strings.TrimSpace(r.FormValue("name")))
	if err != nil {
		return err
	}

	if err := s.auth.Move(pathID(r), hu.Id); err != nil {
		return errors.Join(err, s.hs.DeleteUser(r.Context(), hu.Id))
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) deletePendingAccount(w http.ResponseWriter, r *http.Request) error {
	if err := s.auth.Delete(pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) revokePendingKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteKey(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) revokePendingAPIKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteAPIKey(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/pending")
}

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadPolicy()
	if err != nil {
		return err
	}

	return render(w, r, ui.Policy(data))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WritePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return stay(w, r)
}

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadConfig()
	if err != nil {
		return err
	}

	return render(w, r, ui.Config(data))
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WriteConfig(r.FormValue("data")); err != nil {
		return err
	}

	return restart(w, r)
}
