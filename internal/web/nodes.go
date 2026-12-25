package web

import (
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/common"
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

func byStatus(a, b api.Node) int {
	rank := func(n api.Node) int {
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

	return render(w, r, page.Node(n, d, tags, s.hs.Config().Node.DeviceApproval, s.canApprove(r, n)))
}

func (s *server) registerPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.hs.FetchAuthRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	users, err := s.fetchUsers(r)
	if err != nil {
		return err
	}

	return render(w, r, page.Register(req, users, s.hs.Config().Node.DeviceApproval))
}

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	userID := selectedUserID(r)
	n, err := s.hs.RegisterNode(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		return err
	}

	known := slices.ContainsFunc(nodes, func(m api.Node) bool {
		return m.MachineKey == n.MachineKey && m.Approved && common.OwnerID(m.Owner) == userID
	})

	// Until hs adds a better way
	// https://github.com/juanfont/headscale/issues/3953
	if s.hs.Config().Node.DeviceApproval && !known {
		if err := s.hs.SetNodeApproval(r.Context(), n.Id, false); err != nil {
			return errors.Join(err, s.hs.DeleteNode(r.Context(), n.Id))
		}
	}

	return redirect(w, r, "/aio/nodes/"+n.Id)
}

func (s *server) setNodeApproval(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SetNodeApproval(r.Context(), r.PathValue("id"), r.FormValue("approved") == "on"); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) sshCheckPage(w http.ResponseWriter, r *http.Request) error {
	req, err := s.hs.FetchAuthRequest(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return render(w, r, page.SSHCheck(req))
}

func (s *server) approveCheck(w http.ResponseWriter, r *http.Request) error {
	a, err := s.auth.FromHash(common.Hash(strings.TrimSpace(r.FormValue("token"))))
	if err != nil && !errors.Is(err, auth.ErrNoUser) {
		return err
	}

	if err != nil || a.ID != currentUser(r).ID {
		return errToken
	}

	if err := s.hs.ApproveSSHCheck(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) rejectRequest(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RejectRequest(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) renameNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameNode(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) expireNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.ExpireNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) updateNodeClient(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.UpdateNodeClient(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) setNodeExpiry(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SetNodeExpiry(r.Context(), r.PathValue("id"), r.FormValue("expiry") == "on"); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) setNodeTags(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	if err := s.hs.SetNodeTags(r.Context(), r.PathValue("id"), r.FormValue("revision"), tags); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) setNodeRoutes(w http.ResponseWriter, r *http.Request) error {
	routes := r.PostForm["route"]
	if r.FormValue("exit") == "on" {
		routes = append(routes, "0.0.0.0/0", "::/0")
	}

	if err := s.hs.SetNodeRoutes(r.Context(), r.PathValue("id"), r.FormValue("revision"), routes); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) deleteNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}
