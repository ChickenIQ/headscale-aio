package web

import (
	"net/http"
	"slices"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
)

func (s *server) nodesPage(w http.ResponseWriter, r *http.Request) error {
	nodes, err := s.backend.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	slices.SortStableFunc(nodes, byStatus)

	devices, err := s.backend.FetchDevices(r.Context())
	if err != nil {
		return err
	}

	byID := map[string]v2.Device{}
	for _, d := range devices {
		byID[d.NodeId] = d
	}

	tags, err := s.backend.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Nodes(nodes, byID, tags))
}

func (s *server) nodePage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.backend.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	d, err := s.backend.FetchDevice(r.Context(), n.Id)
	if err != nil {
		return err
	}

	tags, err := s.backend.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Node(n, d, tags))
}

func (s *server) sshPage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.backend.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	login := r.FormValue("user")
	if login == "" || len(n.Addresses) == 0 {
		return redirect(w, r, "/aio/nodes/"+n.Id)
	}

	key, err := s.backend.CreateSSHKey(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.SSH(n, login, key))
}

func (s *server) registerPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.backend.FetchAuthRequest(r.Context(), r.PathValue("id"), v0.AuthRequestKindRegistration)
	if err != nil {
		return err
	}

	users, err := s.backend.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Register(req, users))
}

func (s *server) sshCheckPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.backend.FetchAuthRequest(r.Context(), r.PathValue("id"), v0.AuthRequestKindSshCheck)
	if err != nil {
		return err
	}

	return render(w, r, ui.SSHCheck(req))
}

func (s *server) keysPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.backend.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	keys, err := s.backend.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	rank := func(k v0.AuthKey) int {
		if k.State == v0.AuthKeyStateValid {
			return 0
		}

		return 1
	}

	slices.SortStableFunc(keys, func(a, b v0.AuthKey) int {
		return rank(a) - rank(b)
	})

	tags, err := s.backend.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Keys(keys, users, tags))
}

func (s *server) keyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.backend.FetchKey(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	nodes, err := s.backend.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	nodes = slices.DeleteFunc(nodes, func(n v0.Node) bool {
		id, _ := n.AuthKeyId.Get()
		return id != k.Id
	})

	slices.SortStableFunc(nodes, byStatus)
	return render(w, r, ui.Key(k, nodes))
}

func (s *server) usersPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.backend.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Users(users))
}

func (s *server) userPage(w http.ResponseWriter, r *http.Request) error {
	u, err := s.backend.FetchUser(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	var apiKeys []v0.APIKey
	if u.AtLeast(auth.Admin) && auth.CurrentAccount(r.Context()).AtLeast(auth.Admin) {
		apiKeys, err = s.backend.FetchAPIKeys(r.Context())
		if err != nil {
			return err
		}

		apiKeys = slices.DeleteFunc(apiKeys, func(k v0.APIKey) bool { return k.Owner.GetOrEmpty().User.GetOrEmpty().Id != u.Id })
	}

	return render(w, r, ui.User(u.User, u.Account, apiKeys))
}

func (s *server) pendingPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.backend.FetchUsers(r.Context())
	if err != nil {
		return err
	}

	apiKeys, err := s.backend.FetchAPIKeys(r.Context())
	if err != nil {
		return err
	}

	joinKeys, err := s.backend.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	p := ui.PendingItems{Accounts: map[string]auth.Account{}}
	for _, u := range users {
		if u.User.Id == "" {
			p.Orphans = append(p.Orphans, u.Account)
			continue
		}

		if u.Email != "" || u.DisplayName != "" || u.ProfilePicUrl != "" || u.Provider != v0.UserProviderLocal {
			p.Unsupported = append(p.Unsupported, u.User)
		}

		if u.Account.Id == "" {
			p.Users = append(p.Users, u.User)
			continue
		}

		p.Accounts[u.Id] = u.Account
	}

	p.APIKeys = slices.DeleteFunc(apiKeys, func(k v0.APIKey) bool {
		return k.State != v0.APIKeyStateValid || p.Accounts[k.Owner.GetOrEmpty().User.GetOrEmpty().Id].AtLeast(auth.Admin)
	})

	p.JoinKeys = slices.DeleteFunc(joinKeys, func(k v0.AuthKey) bool {
		id := k.Owner.GetOrEmpty().User.GetOrEmpty().Id
		_, ok := p.Accounts[id]
		return k.State != v0.AuthKeyStateValid || id == "" || ok
	})

	return render(w, r, ui.Pending(p))
}

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.backend.ReadPolicy(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Policy(data))
}

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.backend.ReadConfig(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Config(data))
}
