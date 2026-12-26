package web

import (
	"net/http"
	"slices"
	"strings"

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

func (s *server) renameNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameNode(r.Context(), pathID(r), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) setNodeTags(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	if err := s.hs.SetNodeTags(r.Context(), pathID(r), tags); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) setNodeRoutes(w http.ResponseWriter, r *http.Request) error {
	routes := r.PostForm["route"]
	if r.FormValue("exit") == "on" {
		routes = append(routes, "0.0.0.0/0", "::/0")
	}

	if err := s.hs.SetNodeRoutes(r.Context(), pathID(r), routes); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) setNodeExpiry(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SetNodeExpiry(r.Context(), pathID(r), r.FormValue("expiry") == "on"); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) setNodeApproval(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SetNodeApproval(r.Context(), pathID(r), r.FormValue("approved") == "on"); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) expireNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.ExpireNode(r.Context(), pathID(r)); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) updateNodeClient(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.UpdateNodeClient(r.Context(), pathID(r)); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) deleteNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteNode(r.Context(), pathID(r)); err != nil {
		return err
	}

	return back(w, r)
}

func byStatus(a, b v0.Node) int {
	rank := func(n v0.Node) int {
		switch {
		case n.Expired:
			return 3
		case !n.Approved:
			return 0
		case n.ConnectedToControl:
			return 1
		}

		return 2
	}

	return rank(a) - rank(b)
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

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.RegisterNode(r.Context(), pathID(r), formUserID(r))
	if err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes/"+n.Id)
}

func (s *server) sshCheckPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), v0.AuthRequestKindSshCheck)
	if err != nil {
		return err
	}

	return render(w, r, ui.SSHCheck(req))
}

func (s *server) approveSSHCheck(w http.ResponseWriter, r *http.Request) error {
	a, err := s.formAccount(r)
	if err != nil {
		return err
	}

	if a.ID != caller(r).ID {
		return errToken
	}

	if err := s.hs.ApproveSSHCheck(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) rejectRequest(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RejectRequest(r.Context(), pathID(r)); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}
