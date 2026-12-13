package web

import (
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) nodesPage(w http.ResponseWriter, r *http.Request) error {
	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	return s.render(w, r, http.StatusOK, ui.Nodes(nodes, s.hs.Config.ServerURL))
}

func (s *server) nodePage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	return s.render(w, r, http.StatusOK, ui.Node(n))
}

func (s *server) registerPage(w http.ResponseWriter, r *http.Request) error {
	users, err := s.fetchAccounts(r)
	if err != nil {
		return err
	}

	return s.render(w, r, http.StatusOK, ui.Register(users))
}

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.RegisterNode(r.Context(), r.PathValue("id"), selectedUserID(r))
	if err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+n.Id, "Device added")
}

func (s *server) renameNode(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.hs.RenameNode(r.Context(), id, strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+id, "Node renamed")
}

func (s *server) expireNode(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.hs.ExpireNode(r.Context(), id); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+id, "Node expired")
}

func (s *server) setNodeExpiry(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.hs.SetNodeExpiry(r.Context(), id, r.FormValue("expiry") == "on"); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+id, "Key expiry updated")
}

func (s *server) setNodeTags(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.hs.SetNodeTags(r.Context(), id, splitTags(r.FormValue("tags"))); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+id, "Tags updated")
}

func (s *server) setNodeRoutes(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := s.hs.SetNodeRoutes(r.Context(), id, r.PostForm["route"]); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes/"+id, "Routes updated")
}

func (s *server) deleteNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return s.redirect(w, r, "/ui/nodes", "Node deleted")
}
