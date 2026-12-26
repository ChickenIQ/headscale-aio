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
	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	slices.SortStableFunc(nodes, byStatus)

	devices, err := s.hs.FetchDevices(r.Context())
	if err != nil {
		return err
	}

	byID := map[string]v2.Device{}
	for _, d := range devices {
		byID[d.NodeId] = d
	}

	tags, err := s.hs.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Nodes(nodes, byID, tags))
}

func (s *server) nodePage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.FetchNode(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	d, err := s.hs.FetchDevice(r.Context(), n.Id)
	if err != nil {
		return err
	}

	var tags []v0.Tag
	if caller(r).Can(auth.ManageTags) {
		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	owner, err := s.findOwner(auth.OwnerID(n.Owner))
	if err != nil {
		return err
	}

	return render(w, r, ui.Node(n, d, tags, caller(r).CanFor(auth.ApproveDevices, owner)))
}

func (s *server) sshPage(w http.ResponseWriter, r *http.Request) error {
	a := caller(r)
	n, err := s.hs.FetchNode(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	login := r.FormValue("user")
	if login == "" || len(n.Addresses) == 0 {
		return back(w, r)
	}

	key, err := s.hs.CreateInternalKey(r.Context(), a.ID)
	if err != nil {
		return err
	}

	return render(w, r, ui.SSH(n, login, key))
}

func (s *server) registerPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), v0.AuthRequestKindRegistration)
	if err != nil {
		return err
	}

	users, err := s.fetchUsers(r.Context())
	if err != nil {
		return err
	}

	users = slices.DeleteFunc(users, func(u auth.User) bool { return !caller(r).CanFor(auth.RegisterDevices, u.Account) })
	return render(w, r, ui.Register(req, users))
}

func (s *server) sshCheckPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), v0.AuthRequestKindSshCheck)
	if err != nil {
		return err
	}

	return render(w, r, ui.SSHCheck(req))
}

func (s *server) keysPage(w http.ResponseWriter, r *http.Request) error {
	a := caller(r)
	all, err := s.fetchUsers(r.Context())
	if err != nil {
		return err
	}

	owners := map[string]auth.Account{}
	for _, u := range all {
		owners[u.ID] = u.Account
	}

	keys, err := s.hs.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	keys = slices.DeleteFunc(keys, func(k v0.AuthKey) bool {
		return !a.CanFor(auth.ViewKeys, owners[auth.OwnerID(k.Owner)])
	})

	rank := func(k v0.AuthKey) int {
		if k.State == v0.AuthKeyStateValid {
			return 0
		}

		return 1
	}

	slices.SortStableFunc(keys, func(a, b v0.AuthKey) int { return rank(a) - rank(b) })

	users := slices.DeleteFunc(all, func(u auth.User) bool { return !a.CanFor(auth.CreateKeys, u.Account) })

	var tags []v0.Tag
	if a.Can(auth.ManageTags) {
		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, ui.Keys(keys, users, tags))
}

func (s *server) keyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.hs.FetchKey(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	nodes, err := s.hs.FetchNodes(r.Context())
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

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadPolicy()
	if err != nil {
		return err
	}

	return render(w, r, ui.Policy(data))
}

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadConfig()
	if err != nil {
		return err
	}

	return render(w, r, ui.Config(data))
}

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
		roles[a.ID] = a.Role
	}

	unsupported := slices.DeleteFunc(slices.Clone(users), func(u v0.User) bool {
		return u.Email == "" && u.DisplayName == "" && u.ProfilePicUrl == "" && u.Provider == v0.UserProviderLocal
	})

	accounts = slices.DeleteFunc(accounts, func(a auth.Account) bool {
		return slices.ContainsFunc(users, func(u v0.User) bool { return u.Id == a.ID })
	})

	users = slices.DeleteFunc(users, func(u v0.User) bool {
		_, ok := roles[u.Id]
		return ok
	})

	apiKeys = slices.DeleteFunc(apiKeys, func(k v0.APIKey) bool {
		owner, _ := k.Owner.GetOrEmpty().User.Get()
		return k.State != v0.APIKeyStateValid || (auth.Account{Role: roles[owner.Id]}).Can(auth.HaveAPIKeys)
	})

	joinKeys = slices.DeleteFunc(joinKeys, func(k v0.AuthKey) bool {
		owner := auth.OwnerID(k.Owner)
		_, ok := roles[owner]
		return k.State != v0.AuthKeyStateValid || owner == "" || ok
	})

	return render(w, r, ui.Pending(users, unsupported, accounts, joinKeys, apiKeys, roles))
}
