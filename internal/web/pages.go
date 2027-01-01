package web

import (
	"net/http"
	"slices"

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

	keys, apiKeys, err := s.backend.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	tags, err := s.backend.FetchTags(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, ui.Keys(keys, apiKeys, users, tags))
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

func (s *server) apiKeyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.backend.FetchAPIKey(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return render(w, r, ui.APIKey(k))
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

	return render(w, r, ui.User(u))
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
