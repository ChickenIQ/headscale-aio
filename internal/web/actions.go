package web

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	a, err := s.auth.FromHash(common.Hash(strings.TrimSpace(r.FormValue("token"))))
	if errors.Is(err, auth.ErrNoUser) {
		return errToken
	}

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

func (s *server) setNodeApproval(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SetNodeApproval(r.Context(), r.PathValue("id"), r.FormValue("approved") == "on"); err != nil {
		return err
	}

	return s.nodePage(w, r)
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

func (s *server) deleteNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) setNodeTags(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	if err := s.hs.SetNodeTags(r.Context(), r.PathValue("id"), tags); err != nil {
		return err
	}

	return s.nodePage(w, r)
}

func (s *server) setNodeRoutes(w http.ResponseWriter, r *http.Request) error {
	routes := r.PostForm["route"]
	if r.FormValue("exit") == "on" {
		routes = append(routes, "0.0.0.0/0", "::/0")
	}

	if err := s.hs.SetNodeRoutes(r.Context(), r.PathValue("id"), routes); err != nil {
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

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	userID := formUserID(r)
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

func (s *server) approveSSHCheck(w http.ResponseWriter, r *http.Request) error {
	a, err := s.auth.FromHash(common.Hash(strings.TrimSpace(r.FormValue("token"))))
	if errors.Is(err, auth.ErrNoUser) {
		return errToken
	}

	if err != nil {
		return err
	}

	if a.ID != currentUser(r).ID {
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

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	a := currentUser(r)
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	// Admin only until hs exposes tag owners
	if len(tags) > 0 && !a.IsAdmin() {
		return errDenied
	}

	description := strings.TrimSpace(r.FormValue("description"))
	if description == backend.InternalKeyDescription {
		return errDenied
	}

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	body := api.CreateAuthKeyBody{
		Preapproved: new(r.FormValue("preapproved") != "" && a.Role.AtLeast(auth.Manager)),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		UserId:      new(formUserID(r)),
		Description: new(description),
		Expiry:      expiry,
	}

	if len(tags) > 0 {
		body.Tags, body.UserId = &tags, nil
	}

	key, err := s.hs.CreateKey(r.Context(), body)
	if err != nil {
		return err
	}

	return render(w, r, page.KeySecret(key, s.hs.Config().ServerURL))
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteKey(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return s.keyPage(w, r)
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := auth.Role(r.FormValue("role"))
	if !currentUser(r).CanManageRole(role) {
		return errDenied
	}

	_, token, err := s.hs.CreateUser(r.Context(), name, role)
	if err != nil {
		return err
	}

	return render(w, r, page.Secret(token))
}

func (s *server) resetToken(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	token, err := s.auth.NewToken(id)
	if err != nil {
		return err
	}

	if id == currentUser(r).ID {
		if err := s.auth.Renew(r.Context(), common.Hash(token)); err != nil {
			return err
		}
	}

	return render(w, r, page.Secret(token))
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	id, role := r.PathValue("id"), auth.Role(r.FormValue("role"))
	if !currentUser(r).CanManageRole(role) {
		return errDenied
	}

	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	// API keys have full access, so only admins may have them
	if role != auth.Admin {
		keys, err := s.hs.FetchAPIKeys(r.Context(), id)
		if err != nil {
			return err
		}

		if slices.ContainsFunc(keys, func(k api.APIKey) bool { return k.State == api.APIKeyStateValid }) {
			return fmt.Errorf("%w: revoke their API keys first", errDenied)
		}
	}

	if err := s.auth.SetRole(id, role); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameUser(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteUser(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/users")
}

func (s *server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	s.apiKeyMu.Lock()
	defer s.apiKeyMu.Unlock()

	id := r.PathValue("id")
	a, err := s.auth.Find(id)
	if err != nil {
		return err
	}

	if a.Role != auth.Admin {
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

	return render(w, r, page.Secret(key))
}

func (s *server) revokeAPIKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteAPIKey(r.Context(), r.PathValue("key")); err != nil {
		return err
	}

	return s.userPage(w, r)
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WritePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return s.policyPage(w, r)
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WriteConfig(r.FormValue("data")); err != nil {
		return err
	}
	defer common.Restart()

	return render(w, r, page.Restarting())
}
