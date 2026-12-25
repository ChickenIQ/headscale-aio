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

	"github.com/alexedwards/scs/v2"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func Run(ctx context.Context, addr string, h *backend.Backend) error {
	mux, err := routes(ctx, h)
	if err != nil {
		return err
	}

	return serve(ctx, addr, mux)
}

func routes(ctx context.Context, h *backend.Backend) (*http.ServeMux, error) {
	s, err := newServer(ctx, h)
	if err != nil {
		return nil, err
	}

	limit := rateLimit(h.Config())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ui/app.css", page.ServeCSS)

	mux.Handle("/", h.HTTPHandler())
	mux.Handle("GET /{$}", http.RedirectHandler("/ui/nodes", http.StatusFound))
	mux.Handle("GET /ui/", http.RedirectHandler("/ui/nodes", http.StatusFound))
	mux.Handle("GET /admin", http.RedirectHandler("/ui/nodes", http.StatusFound))

	mux.HandleFunc("GET /register/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ui/register/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	mux.HandleFunc("GET /auth/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ui/ssh-check/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	public := func(p string, fn handler) { mux.Handle(p, limit(s.wrap(backend.None, fn))) }
	viewer := func(p string, fn handler) { mux.Handle(p, s.wrap(backend.Viewer, fn)) }
	member := func(p string, fn handler) { mux.Handle(p, s.wrap(backend.Member, fn)) }
	manager := func(p string, fn handler) { mux.Handle(p, s.wrap(backend.Manager, fn)) }
	admin := func(p string, fn handler) { mux.Handle(p, s.wrap(backend.Admin, fn)) }

	public("POST /ui/login", s.login)
	public("GET /ui/login", s.loginPage)

	viewer("POST /ui/logout", s.logout)

	viewer("GET /ui/nodes", s.nodesPage)
	viewer("GET /ui/nodes/{id}", s.nodePage)

	member("GET /ui/nodes/{id}/ssh", s.sshPage)
	member("POST /ui/nodes/{id}/rename", s.requireNodeManager(s.renameNode))
	member("POST /ui/nodes/{id}/expire", s.requireNodeManager(s.expireNode))
	member("POST /ui/nodes/{id}/delete", s.requireNodeManager(s.deleteNode))
	member("POST /ui/nodes/{id}/update", s.requireNodeManager(s.updateNodeClient))

	manager("POST /ui/nodes/{id}/approval", s.requireNodeApprover(s.setNodeApproval))

	admin("POST /ui/nodes/{id}/tags", s.setNodeTags)
	admin("POST /ui/nodes/{id}/routes", s.setNodeRoutes)
	admin("POST /ui/nodes/{id}/expiry", s.setNodeExpiry)

	member("GET /ui/register/{id}", s.requireRegistration(s.registerPage))
	member("POST /ui/register/{id}", s.requireRegistration(s.registerNode))
	member("POST /ui/register/{id}/reject", s.requireRegistration(s.rejectRequest))

	viewer("GET /ui/ssh-check/{id}", s.requireSSHCheckOwner(s.sshCheckPage))
	viewer("POST /ui/ssh-check/{id}", s.requireSSHCheckOwner(s.approveCheck))
	viewer("POST /ui/ssh-check/{id}/reject", s.requireSSHCheckOwner(s.rejectRequest))

	viewer("GET /ui/keys", s.keysPage)
	viewer("GET /ui/keys/{id}", s.requireKeyViewer(s.keyPage))

	member("POST /ui/keys", s.createKey)
	member("POST /ui/keys/{id}/revoke", s.requireKeyManager(s.revokeKey))

	viewer("GET /ui/users", s.usersPage)
	viewer("GET /ui/users/{id}", s.requireSelfOrManager(s.userPage))
	viewer("POST /ui/users/{id}/token", s.requireSelfOrManager(s.newToken))

	manager("POST /ui/users", s.createUser)
	manager("POST /ui/users/{id}/role", s.requireUserManager(s.setUserRole))
	manager("POST /ui/users/{id}/rename", s.requireUserManager(s.renameUser))
	manager("POST /ui/users/{id}/delete", s.requireUserManager(s.deleteUser))

	admin("POST /ui/users/{id}/api-keys", s.createAPIKey)
	admin("POST /ui/users/{id}/api-keys/{key}/revoke", s.revokeAPIKey)

	admin("GET /ui/policy", s.policyPage)
	admin("POST /ui/policy", s.savePolicy)

	admin("GET /ui/config", s.configPage)
	admin("POST /ui/config", s.saveConfig)

	return mux, nil
}

func newServer(ctx context.Context, h *backend.Backend) (*server, error) {
	sessions, err := h.Sessions(ctx)
	if err != nil {
		return nil, err
	}

	sm := scs.New()
	sm.Lifetime = 30 * 24 * time.Hour
	sm.HashTokenInStore = true
	sm.Cookie.Secure = true
	sm.Cookie.Path = "/ui"
	sm.Store = sessions

	return &server{sm: sm, hs: h}, nil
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

func (s *server) fetchUsers(r *http.Request) ([]backend.User, error) {
	if !currentUser(r).IsAdmin() {
		return nil, nil
	}

	return s.hs.FetchAccounts()
}

func selectedUserID(r *http.Request) string {
	a := currentUser(r)
	if !a.IsAdmin() {
		return a.ID
	}

	return r.FormValue("user")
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
