package web

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) wrap(minRole backend.Role, handle handler) http.Handler {
	h := func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		defer cancel()

		r = r.WithContext(ctx)
		acc, ok := s.hs.FromHash(s.sm.GetString(r.Context(), "hash"))
		if minRole != backend.None && !ok {
			http.Redirect(w, r, "/ui/login", http.StatusSeeOther)
			return
		}

		if err := s.hs.UpdateLastSeen(acc); err != nil {
			handleError(w, r, err)
			return
		}

		r = r.WithContext(backend.WithAccount(r.Context(), acc))
		if minRole != backend.None && !acc.Role.AtLeast(minRole) {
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

	return http.NewCrossOriginProtection().Handler(s.sm.LoadAndSave(http.HandlerFunc(h)))
}

func (s *server) requireNodeManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		if !currentAccount(r).CanManage(n.Owner) {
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
	a := currentAccount(r)
	if a.IsAdmin() {
		return true
	}

	if a.Role != backend.Manager {
		return false
	}

	user, err := n.Owner.GetOrEmpty().User.Get()
	if err != nil {
		return false
	}

	owner, ok := s.hs.FetchAccount(user.Id)
	return ok && owner.Role != backend.Admin
}

func (s *server) requireKeyViewer(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
		if err != nil {
			return err
		}

		a := currentAccount(r)
		owner, _ := k.Owner.GetOrEmpty().User.Get()
		if k.Description == internalDescription || !a.IsAdmin() && owner.Id != a.UserID {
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

		if !currentAccount(r).CanManage(k.Owner) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireUserManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		u, ok := s.hs.FetchAccount(r.PathValue("id"))
		if !ok {
			return errNotFound
		}

		if !currentAccount(r).CanManageRole(u.Role) {
			return errDenied
		}

		return next(w, r)
	}
}

func (s *server) requireSelfOrManager(next handler) handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		if r.PathValue("id") == currentAccount(r).UserID {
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

		owner, err := n.Owner.GetOrEmpty().User.Get()
		if err != nil || owner.Id != currentAccount(r).UserID {
			return fmt.Errorf("%w: only the owner of %s can allow this", errDenied, n.Name)
		}

		return next(w, r)
	}
}

func (s *server) loginPage(w http.ResponseWriter, r *http.Request) error {
	if s.setupToken != "" {
		return redirect(w, r, "/ui/setup")
	}

	return render(w, r, page.Login())
}

func (s *server) login(w http.ResponseWriter, r *http.Request) error {
	a, ok := s.hs.Login(strings.TrimSpace(r.FormValue("token")))
	if !ok {
		return errToken
	}

	if err := s.renewSession(r.Context(), "hash", a.Hash); err != nil {
		return err
	}

	return redirect(w, r, "/ui/nodes")
}

func (s *server) renewSession(ctx context.Context, key string, value any) error {
	if err := s.sm.RenewToken(ctx); err != nil {
		return err
	}

	s.sm.Put(ctx, key, value)
	return nil
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) error {
	if err := s.sm.Destroy(r.Context()); err != nil {
		return err
	}

	return redirect(w, r, "/ui/login")
}

func currentAccount(r *http.Request) backend.Account {
	return backend.FromContext(r.Context())
}
