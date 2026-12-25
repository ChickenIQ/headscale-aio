package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) wrap(minRole auth.Role, handle handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		defer cancel()

		r = r.WithContext(ctx)
		a, err := s.auth.FromSession(r.Context())
		u := auth.User{Account: a}
		if err == nil && !s.recovery {
			u, err = s.hs.FetchUser(r.Context(), a.ID)
		}

		if err != nil && !errors.Is(err, auth.ErrNoUser) {
			handleError(w, r, err)
			return
		}

		if minRole != auth.None && err != nil {
			http.Redirect(w, r, "/aio/login", http.StatusSeeOther)
			return
		}

		r = r.WithContext(auth.WithUser(r.Context(), u))
		if minRole != auth.None && !u.Role.AtLeast(minRole) {
			handleError(w, r, errDenied)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := handle(w, r); err != nil {
			handleError(w, r, err)
		}
	}

	return http.NewCrossOriginProtection().Handler(s.auth.LoadAndSave(http.HandlerFunc(h)))
}

func (s *server) requireNodeManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if !currentUser(r).CanManage(common.OwnerID(n.Owner)) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireNodeApprover(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if !s.canApprove(r, n) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) canApprove(r *http.Request, n *api.Node) bool {
	a := currentUser(r)
	if a.IsAdmin() {
		return true
	}

	if a.Role != auth.Manager {
		return false
	}

	owner, err := s.auth.Find(common.OwnerID(n.Owner))
	return err == nil && owner.Role != auth.Admin
}

func (s *server) requireKeyViewer(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		a := currentUser(r)
		if k.Description == internalDescription || !a.IsAdmin() && common.OwnerID(k.Owner) != a.ID {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireKeyManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if !currentUser(r).CanManage(common.OwnerID(k.Owner)) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireUserManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		u, err := s.auth.Find(r.PathValue("id"))
		if err != nil {
			return err
		}

		if !currentUser(r).CanManageRole(u.Role) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireSelfOrManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if r.PathValue("id") == currentUser(r).ID {
			return next(w, r)
		}

		return s.requireUserManager(next)(w, r)
	}
}

func (s *server) requireRegistration(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		req, err := s.hs.FetchAuthRequest(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if req.Kind != api.AuthRequestKindRegistration {
			return errNotFound
		}

		return next(w, r)
	}
}

func (s *server) requireSSHCheckOwner(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		req, err := s.hs.FetchAuthRequest(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if req.Kind != api.AuthRequestKindSshCheck {
			return errNotFound
		}

		src, err := req.Source.Get()
		if err != nil {
			return err
		}

		n, err := s.hs.FetchNode(r.Context(), src.Id)
		if err != nil {
			return err
		}

		if common.OwnerID(n.Owner) != currentUser(r).ID {
			return fmt.Errorf("%w: only the owner of %s can allow this", errDenied, n.Name)
		}

		return next(w, r)
	}
}

func (s *server) loginPage(w http.ResponseWriter, r *http.Request) error {
	return render(w, r, page.Login())
}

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

func currentUser(r *http.Request) auth.User {
	return auth.CurrentUser(r.Context())
}
