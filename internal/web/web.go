package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func Run(ctx context.Context, addr string, h *backend.Backend, a *auth.Store) error {
	return serve(ctx, addr, routes(h, a))
}

func routes(h *backend.Backend, a *auth.Store) *http.ServeMux {
	s := &server{auth: a, hs: h}

	limit := rateLimit(h.Config())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /aio/app.css", page.ServeCSS)

	mux.Handle("/", h.HTTPHandler())
	mux.Handle("GET /{$}", http.RedirectHandler("/aio/nodes", http.StatusFound))
	mux.Handle("GET /aio/", http.RedirectHandler("/aio/nodes", http.StatusFound))
	mux.Handle("GET /admin", http.RedirectHandler("/aio/nodes", http.StatusFound))

	mux.HandleFunc("GET /register/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/aio/register/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	mux.HandleFunc("GET /auth/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/aio/ssh-check/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	public := func(p string, fn handler) { mux.Handle(p, limit(s.wrap(auth.None, fn))) }
	viewer := func(p string, fn handler) { mux.Handle(p, s.wrap(auth.Viewer, fn)) }
	member := func(p string, fn handler) { mux.Handle(p, s.wrap(auth.Member, fn)) }
	manager := func(p string, fn handler) { mux.Handle(p, s.wrap(auth.Manager, fn)) }
	admin := func(p string, fn handler) { mux.Handle(p, s.wrap(auth.Admin, fn)) }

	public("POST /aio/login", s.login)
	public("GET /aio/login", s.loginPage)

	viewer("POST /aio/logout", s.logout)

	viewer("GET /aio/nodes", s.nodesPage)
	viewer("GET /aio/nodes/{id}", s.nodePage)

	member("GET /aio/nodes/{id}/ssh", s.sshPage)
	member("POST /aio/nodes/{id}/rename", s.requireNodeManager(s.renameNode))
	member("POST /aio/nodes/{id}/expire", s.requireNodeManager(s.expireNode))
	member("POST /aio/nodes/{id}/delete", s.requireNodeManager(s.deleteNode))
	member("POST /aio/nodes/{id}/update", s.requireNodeManager(s.updateNodeClient))

	manager("POST /aio/nodes/{id}/approval", s.requireNodeApprover(s.setNodeApproval))

	admin("POST /aio/nodes/{id}/tags", s.setNodeTags)
	admin("POST /aio/nodes/{id}/routes", s.setNodeRoutes)
	admin("POST /aio/nodes/{id}/expiry", s.setNodeExpiry)

	member("GET /aio/register/{id}", s.requireRegistration(s.registerPage))
	member("POST /aio/register/{id}", s.requireRegistration(s.registerNode))
	member("POST /aio/register/{id}/reject", s.requireRegistration(s.rejectRequest))

	viewer("GET /aio/ssh-check/{id}", s.requireSSHCheckOwner(s.sshCheckPage))
	viewer("POST /aio/ssh-check/{id}", s.requireSSHCheckOwner(s.approveCheck))
	viewer("POST /aio/ssh-check/{id}/reject", s.requireSSHCheckOwner(s.rejectRequest))

	viewer("GET /aio/keys", s.keysPage)
	viewer("GET /aio/keys/{id}", s.requireKeyViewer(s.keyPage))

	member("POST /aio/keys", s.createKey)
	member("POST /aio/keys/{id}/revoke", s.requireKeyManager(s.revokeKey))

	viewer("GET /aio/users", s.usersPage)
	viewer("GET /aio/users/{id}", s.requireSelfOrManager(s.userPage))
	viewer("POST /aio/users/{id}/token", s.requireSelfOrManager(s.newToken))

	manager("POST /aio/users", s.createUser)
	manager("POST /aio/users/{id}/role", s.requireUserManager(s.setUserRole))
	manager("POST /aio/users/{id}/rename", s.requireUserManager(s.renameUser))
	manager("POST /aio/users/{id}/delete", s.requireUserManager(s.deleteUser))

	admin("POST /aio/users/{id}/api-keys", s.createAPIKey)
	admin("POST /aio/users/{id}/api-keys/{key}/revoke", s.revokeAPIKey)

	admin("GET /aio/policy", s.policyPage)
	admin("POST /aio/policy", s.savePolicy)

	admin("GET /aio/config", s.configPage)
	admin("POST /aio/config", s.saveConfig)

	return mux
}

func restart() {
	syscall.Kill(os.Getpid(), syscall.SIGUSR1)
}

func serve(ctx context.Context, addr string, h http.Handler) error {
	srv := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second}
	context.AfterFunc(ctx, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		srv.Shutdown(ctx)
	})

	log.Printf("listening on http://%s", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}

func (s *server) fetchUsers(r *http.Request) ([]auth.User, error) {
	if !currentUser(r).IsAdmin() {
		return nil, nil
	}

	return s.hs.FetchUsers(r.Context())
}

func selectedUserID(r *http.Request) string {
	a := currentUser(r)
	if !a.IsAdmin() {
		return a.ID
	}

	return r.FormValue("user")
}

func checkVersion(r *http.Request, read func() (string, error)) error {
	data, err := read()
	if err != nil {
		return err
	}

	if common.Hash(data) != r.FormValue("version") {
		return errChanged
	}

	return nil
}

func formExpiry(r *http.Request) (*time.Time, error) {
	days, err := strconv.Atoi(r.FormValue("days"))
	if err != nil || days < 0 {
		return nil, fmt.Errorf("%w: days", errInvalid)
	}

	if days == 0 {
		days = 36500
	}

	return new(time.Now().Add(time.Duration(min(days, 36500)) * 24 * time.Hour)), nil
}

func formTags(r *http.Request) ([]string, error) {
	var tags []string
	if v := r.FormValue("tags"); v != "" {
		if err := json.Unmarshal([]byte(v), &tags); err != nil {
			return nil, fmt.Errorf("%w: tags", errInvalid)
		}
	}

	return tags, nil
}
