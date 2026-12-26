package web

import (
	"net/http"
	"slices"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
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

	byID := map[string]apiv2.Device{}
	for _, d := range devices {
		byID[d.NodeId] = d
	}

	tags, err := s.hs.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, page.Nodes(nodes, byID, tags, s.hs.Config().ServerURL))
}

func (s *server) nodePage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	d, err := s.hs.FetchDevice(r.Context(), n.Id)
	if err != nil {
		return err
	}

	var tags []api.Tag
	if currentUser(r).IsAdmin() {
		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, page.Node(n, d, tags, s.hs.Config().Node.DeviceApproval, canApproveNode(r) == nil))
}

func (s *server) sshPage(w http.ResponseWriter, r *http.Request) error {
	n, a := resource[*api.Node](r), currentUser(r)
	if s.hs.Config().Node.DeviceApproval && !a.Role.AtLeast(auth.Manager) {
		return errDenied
	}

	user := r.FormValue("user")
	if user == "" || len(n.Addresses) == 0 {
		return redirect(w, r, "/aio/nodes/"+n.Id)
	}

	key, err := s.hs.CreateInternalKey(r.Context(), a.ID)
	if err != nil {
		return err
	}

	return render(w, r, page.SSH(n, user, key))
}

func (s *server) registerPage(w http.ResponseWriter, r *http.Request) error {
	var users []auth.User
	if currentUser(r).IsAdmin() {
		var err error
		users, err = s.hs.FetchUsers(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, page.Register(resource[*api.AuthRequest](r), users, s.hs.Config().Node.DeviceApproval))
}

func (s *server) sshCheckPage(w http.ResponseWriter, r *http.Request) error {
	return render(w, r, page.SSHCheck(resource[*api.AuthRequest](r)))
}

func (s *server) keysPage(w http.ResponseWriter, r *http.Request) error {
	a := currentUser(r)
	userID := a.ID
	if a.IsAdmin() {
		userID = ""
	}

	keys, err := s.hs.FetchKeys(r.Context(), userID)
	if err != nil {
		return err
	}

	rank := func(k api.AuthKey) int {
		if k.State == api.AuthKeyStateValid {
			return 0
		}

		return 1
	}

	slices.SortStableFunc(keys, func(a, b api.AuthKey) int { return rank(a) - rank(b) })

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	counts := map[string]int{}
	for _, n := range nodes {
		if id, err := n.AuthKeyId.Get(); err == nil {
			counts[id]++
		}
	}

	var users []auth.User
	var tags []api.Tag
	if a.IsAdmin() {
		users, err = s.hs.FetchUsers(r.Context())
		if err != nil {
			return err
		}

		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, page.Keys(keys, counts, users, tags, s.hs.Config().Node.DeviceApproval))
}

func (s *server) keyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	nodes = slices.DeleteFunc(nodes, func(n api.Node) bool {
		id, _ := n.AuthKeyId.Get()
		return id != k.Id
	})

	slices.SortStableFunc(nodes, byStatus)
	return render(w, r, page.Key(k, nodes))
}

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

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadPolicy()
	if err != nil {
		return err
	}

	return render(w, r, page.Policy(data))
}

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadConfig()
	if err != nil {
		return err
	}

	return render(w, r, page.Config(data, s.hs.Config().ServerURL))
}
