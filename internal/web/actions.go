package web

import (
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.Auth().Login(r.Context(), r.FormValue("token")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.Auth().Destroy(r.Context()); err != nil {
		return err
	}

	return redirect(w, r, "/aio/login")
}

func (s *server) backfillIPs(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.BackfillIPs(r.Context()); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) renameNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.RenameNode(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) expireNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.ExpireNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) updateNodeClient(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.UpdateNodeClient(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) deleteNode(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.DeleteNode(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) setNodeTags(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	if err := s.backend.SetNodeTags(r.Context(), r.PathValue("id"), tags); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) setNodeRoutes(w http.ResponseWriter, r *http.Request) error {
	routes := r.PostForm["route"]
	if r.FormValue("exit") == "on" {
		routes = append(routes, "0.0.0.0/0", "::/0")
	}

	if err := s.backend.SetNodeRoutes(r.Context(), r.PathValue("id"), routes); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) setNodeExpiry(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.SetNodeExpiry(r.Context(), r.PathValue("id"), r.FormValue("expiry") == "on"); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) setNodeApproval(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.SetNodeApproval(r.Context(), r.PathValue("id"), r.FormValue("approved") == "on"); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) registerNode(w http.ResponseWriter, r *http.Request) error {
	id, err := s.backend.RegisterNode(r.Context(), r.PathValue("id"), formUserID(r))
	if err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes/"+id)
}

func (s *server) rejectRequest(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.RejectRequest(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) approveSSHCheck(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.ApproveSSHCheck(r.Context(), r.PathValue("id"), r.FormValue("token")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/nodes")
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	key, err := s.backend.CreateKey(r.Context(), v0.CreateAuthKeyBody{
		Description: new(strings.TrimSpace(r.FormValue("description"))),
		Preapproved: new(r.FormValue("preapproved") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		UserId:      new(formUserID(r)),
		Expiry:      expiry,
		Tags:        &tags,
	})
	if err != nil {
		return err
	}

	return render(w, r, ui.KeySecret(key))
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.RevokeKey(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) createAPIKey(w http.ResponseWriter, r *http.Request) error {
	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	key, err := s.backend.CreateAPIKey(r.Context(), r.FormValue("owner"), expiry)
	if err != nil {
		return err
	}

	return render(w, r, ui.Secret(key))
}

func (s *server) revokeAPIKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.RevokeAPIKey(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return redirect(w, r, "/aio/keys")
}

func (s *server) createUser(w http.ResponseWriter, r *http.Request) error {
	role, err := auth.ParseRole(r.FormValue("role"))
	if err != nil {
		return err
	}

	_, token, err := s.backend.CreateUser(r.Context(), strings.TrimSpace(r.FormValue("name")), role)
	if err != nil {
		return err
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) resetToken(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	token, err := s.backend.ResetToken(r.Context(), id)
	if err != nil {
		return err
	}

	if id == auth.CurrentAccount(r.Context()).Id {
		if err := s.backend.Auth().Login(r.Context(), token); err != nil {
			return err
		}
	}

	return render(w, r, ui.Secret(token))
}

func (s *server) setUserRole(w http.ResponseWriter, r *http.Request) error {
	role, err := auth.ParseRole(r.FormValue("role"))
	if err != nil {
		return err
	}

	if err := s.backend.SetUserRole(r.Context(), r.PathValue("id"), role); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) repairUser(w http.ResponseWriter, r *http.Request) error {
	role, err := auth.ParseRole(r.FormValue("role"))
	if r.Form.Has("role") && err != nil {
		return err
	}

	id, token, err := s.backend.RepairUser(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name")), role)
	if err != nil {
		return err
	}

	if token != "" {
		return render(w, r, ui.Secret(token))
	}

	return redirect(w, r, "/aio/users/"+id)
}

func (s *server) renameUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.RenameUser(r.Context(), r.PathValue("id"), strings.TrimSpace(r.FormValue("name"))); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) deleteUser(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.DeleteUser(r.Context(), r.PathValue("id")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.WritePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return done(w, r)
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := s.backend.WriteConfig(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return restart(w, r)
}
