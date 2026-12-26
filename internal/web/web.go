package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/go-chi/chi/v5"
)

func Run(ctx context.Context, addr string, h *backend.Backend, a *auth.Store) error {
	s := &server{auth: a, hs: h}

	r := newRouter(a)
	r.Use(sessionLoader(h.FetchSessionUser))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/nodes"))

		r.Group(func(r chi.Router) {
			r.Use(rateLimiter(h.Config()))
			r.Get("/login", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, page.Login()) }))
			r.Post("/login", handle(s.login))
		})

		r.Group(func(r chi.Router) {
			r.Use(roleChecker(auth.Viewer))
			r.Post("/logout", handle(s.logout))

			r.Route("/nodes", func(r chi.Router) {
				r.Get("/", handle(s.nodesPage))

				r.Route("/{id}", func(r chi.Router) {
					r.Use(resourceLoader(h.FetchNodeOwner))
					r.Use(resourceLoader(h.FetchNode))

					r.Get("/", handle(s.nodePage))
					r.With(roleChecker(auth.Member)).Get("/ssh", handle(s.sshPage))
					r.With(roleChecker(auth.Manager), accessChecker(canApproveNode)).Put("/approval", handle(s.setNodeApproval))

					r.Group(func(r chi.Router) {
						r.Use(roleChecker(auth.Member))
						r.Use(accessChecker(canManageNode))
						r.Put("/name", handle(s.renameNode))
						r.Post("/expire", handle(s.expireNode))
						r.Post("/update", handle(s.updateNodeClient))
						r.Delete("/", handle(s.deleteNode))
					})

					r.Group(func(r chi.Router) {
						r.Use(roleChecker(auth.Admin))
						r.Put("/tags", handle(s.setNodeTags))
						r.Put("/routes", handle(s.setNodeRoutes))
						r.Put("/expiry", handle(s.setNodeExpiry))
					})
				})
			})

			r.Route("/register/{id}", func(r chi.Router) {
				r.Use(roleChecker(auth.Member))
				r.Use(resourceLoader(h.FetchAuthRequest))
				r.Use(accessChecker(isRegistration))

				r.Get("/", handle(s.registerPage))
				r.Post("/", handle(s.registerNode))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/ssh-check/{id}", func(r chi.Router) {
				r.Use(resourceLoader(h.FetchSSHCheckSource))
				r.Use(resourceLoader(h.FetchAuthRequest))
				r.Use(accessChecker(isOwnSSHCheck))

				r.Get("/", handle(s.sshCheckPage))
				r.Post("/", handle(s.approveSSHCheck))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/keys", func(r chi.Router) {
				r.Get("/", handle(s.keysPage))
				r.With(roleChecker(auth.Member)).Post("/", handle(s.createKey))

				r.Route("/{id}", func(r chi.Router) {
					r.Use(resourceLoader(h.FetchKey))
					r.With(accessChecker(canViewKey)).Get("/", handle(s.keyPage))
					r.With(roleChecker(auth.Member), accessChecker(canManageKey)).Delete("/", handle(s.revokeKey))
				})
			})

			r.Route("/users", func(r chi.Router) {
				r.Get("/", handle(s.usersPage))
				r.With(roleChecker(auth.Manager)).Post("/", handle(s.createUser))

				r.Route("/{id}", func(r chi.Router) {
					r.Use(resourceLoader(h.FetchAccount))

					r.Group(func(r chi.Router) {
						r.Use(accessChecker(canViewUser))
						r.Get("/", handle(s.userPage))
						r.Post("/token", handle(s.resetToken))
					})

					r.Group(func(r chi.Router) {
						r.Use(roleChecker(auth.Manager))
						r.Use(accessChecker(canManageUser))
						r.Put("/role", handle(s.setUserRole))
						r.Put("/name", handle(s.renameUser))
						r.Delete("/", handle(s.deleteUser))
					})

					r.Group(func(r chi.Router) {
						r.Use(roleChecker(auth.Admin))
						r.Post("/api-keys", handle(s.createAPIKey))
						r.Delete("/api-keys/{key}", handle(s.revokeAPIKey))
					})
				})
			})

			r.Group(func(r chi.Router) {
				r.Use(roleChecker(auth.Admin))
				r.Get("/policy", handle(s.policyPage))
				r.Put("/policy", handle(s.savePolicy))
				r.Get("/config", handle(s.configPage))
				r.Put("/config", handle(s.saveConfig))
			})
		})
	})

	m := newMux(r)
	m.Handle("/", h.HTTPHandler())
	m.Handle("GET /{$}", redirectTo("/aio/nodes"))
	m.Handle("GET /admin", redirectTo("/aio/nodes"))

	m.HandleFunc("GET /register/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/aio/register/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	m.HandleFunc("GET /auth/{id}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/aio/ssh-check/"+url.PathEscape(r.PathValue("id")), http.StatusFound)
	})

	return serve(ctx, addr, m)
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

func newMux(aio http.Handler) *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /aio/app.css", page.ServeCSS)
	m.Handle("/aio/", aio)
	return m
}

func newRouter(a *auth.Store) *chi.Mux {
	r := chi.NewRouter()
	r.Use(http.NewCrossOriginProtection().Handler)
	r.Use(contextDetacher)
	r.Use(a.LoadAndSave)
	r.Use(formParser)

	return r
}
