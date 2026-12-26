package web

import (
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	a, err := s.formAccount(r)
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
	if err := s.hs.SetNodeApproval(r.Context(), pathID(r), r.FormValue("approved") == "on"); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) renameNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameNode(r.Context(), pathID(r), strings.TrimSpace(r.FormValue("name"))); err != nil {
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

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.RegisterNode(r.Context(), pathID(r), formUserID(r))
	if err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes/"+n.Id)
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

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	a := caller(r)
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	// Admin only until hs exposes tag owners
	if len(tags) > 0 && !a.Can(auth.ManageTags) {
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

	owner, err := s.formOwner(r)
	if err != nil {
		return err
	}

	body := api.CreateAuthKeyBody{
		Preapproved: new(r.FormValue("preapproved") != "" && a.CanFor(auth.ApproveDevices, owner)),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		UserId:      new(owner.ID),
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
	if err := s.hs.DeleteKey(r.Context(), pathID(r)); err != nil {
		return err
	}

	return stay(w, r)
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	name := strings.TrimSpace(r.FormValue("name"))
	role := auth.Role(r.FormValue("role"))
	if !role.IsValid() || !caller(r).CanFor(auth.ManageUsers, auth.Account{Role: role}) {
		return errDenied
	}

	a, token, err := s.hs.CreateUser(r.Context(), name, role)
	if err != nil {
		return err
	}

	if !a.Can(auth.LogIn) {
		return redirect(w, r, "/aio/users/"+a.ID)
	}

	return render(w, r, page.Secret(token))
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

	if id == caller(r).ID {
		if err := s.auth.Renew(r.Context(), common.Hash(token)); err != nil {
			return err
		}
	}

	return render(w, r, page.Secret(token))
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	role := auth.Role(r.FormValue("role"))
	if !role.IsValid() || !caller(r).CanFor(auth.ManageUsers, auth.Account{Role: role}) {
		return errDenied
	}

	if err := s.auth.SetRole(pathID(r), role); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.RenameUser(r.Context(), pathID(r), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return back(w, r)
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteUser(r.Context(), pathID(r)); err != nil {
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

	if !a.Can(auth.HoldAPIKeys) {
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

	return redirect(w, r, "/aio/users/"+pathID(r))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WritePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return stay(w, r)
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.WriteConfig(r.FormValue("data")); err != nil {
		return err
	}

	return restart(w, r)
}
