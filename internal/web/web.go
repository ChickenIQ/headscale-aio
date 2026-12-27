package web

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"syscall"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
)

const (
	RestartSignal = syscall.SIGUSR1
	streamType    = "text/vnd.turbo-stream.html"
)

type handler func(http.ResponseWriter, *http.Request) error

type server struct {
	hs   *hs.Headscale
	auth *auth.Store
}

func Run(ctx context.Context, addr string, h *hs.Headscale, a *auth.Store) error {
	s := &server{auth: a, hs: h}

	r := newRouter(a)
	r.Use(s.configLoader)
	r.Use(sessionLoader(s.sessionUser))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/nodes"))

		r.Group(func(r chi.Router) {
			r.Use(rateLimiter(h.Config()))
			r.Get("/login", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, ui.Login()) }))
			r.Post("/login", handle(s.login))
		})

		r.Group(func(r chi.Router) {
			r.Use(require(auth.View))
			r.Post("/logout", handle(s.logout))

			r.Route("/nodes", func(r chi.Router) {
				r.Get("/", handle(s.nodesPage))

				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", handle(s.nodePage))

					r.Group(func(r chi.Router) {
						r.Use(requireFor(auth.ManageNodes, s.nodeOwner))

						r.Put("/name", handle(s.renameNode))
						r.Post("/expire", handle(s.expireNode))
						r.Post("/update", handle(s.updateNodeClient))
						r.Delete("/", handle(s.deleteNode))
					})

					r.With(requireFor(auth.ManageTags, s.nodeOwner)).Put("/tags", handle(s.setNodeTags))
					r.With(require(auth.ManageRoutes)).Put("/routes", handle(s.setNodeRoutes))
					r.With(require(auth.ManageExpiry)).Put("/expiry", handle(s.setNodeExpiry))

					r.With(require(auth.UseSSH)).Get("/ssh", handle(s.sshPage))
					r.With(requireFor(auth.ApproveDevices, s.nodeOwner)).Put("/approval", handle(s.setNodeApproval))
				})
			})

			r.Route("/register/{id}", func(r chi.Router) {
				r.Use(requireFor(auth.RegisterDevices, s.registrationOwner))

				r.Get("/", handle(s.registerPage))
				r.With(requireFor(auth.RegisterDevices, s.formOwner)).Post("/", handle(s.registerNode))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/ssh-check/{id}", func(r chi.Router) {
				r.Use(requireFor(auth.ApproveSSH, s.sshCheckOwner))

				r.Get("/", handle(s.sshCheckPage))
				r.Post("/", handle(s.approveSSHCheck))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/keys", func(r chi.Router) {
				r.Get("/", handle(s.keysPage))
				r.With(requireFor(auth.CreateKeys, s.formOwner)).Post("/", handle(s.createKey))

				r.Route("/{id}", func(r chi.Router) {
					r.With(requireFor(auth.ViewKeys, s.keyOwner)).Get("/", handle(s.keyPage))
					r.With(requireFor(auth.RevokeKeys, s.keyOwner)).Delete("/", handle(s.revokeKey))
				})
			})

			r.Route("/users", func(r chi.Router) {
				r.Get("/", handle(s.usersPage))
				r.With(requireFor(auth.ManageUsers, s.formRole)).Post("/", handle(s.createUser))

				r.Route("/{id}", func(r chi.Router) {
					r.Group(func(r chi.Router) {
						r.Use(requireFor(auth.ViewUsers, s.pathAccount))

						r.Get("/", handle(s.userPage))
						r.Post("/token", handle(s.resetToken))
					})

					r.Group(func(r chi.Router) {
						r.Use(requireFor(auth.ManageUsers, s.pathAccount))

						r.With(requireFor(auth.ManageUsers, s.formRole)).Put("/role", handle(s.setUserRole))
						r.Put("/name", handle(s.renameUser))
						r.Delete("/", handle(s.deleteUser))
					})

					r.Group(func(r chi.Router) {
						r.Use(require(auth.ManageAPIKeys))

						r.Post("/api-keys", handle(s.createAPIKey))
						r.Delete("/api-keys/{key}", handle(s.revokeAPIKey))
					})
				})
			})

			r.Route("/pending", func(r chi.Router) {
				r.Use(require(auth.RemediatePending))

				r.Get("/", handle(s.pendingPage))
				r.With(requireFor(auth.ManageUsers, s.formRole)).Post("/users/{id}/account", handle(s.createAccount))
				r.Delete("/users/{id}", handle(s.deletePendingUser))
				r.Delete("/users/{id}/profile", handle(s.clearUserProfile))
				r.Post("/accounts/{id}/user", handle(s.recreateUser))
				r.Delete("/accounts/{id}", handle(s.deletePendingAccount))
				r.Delete("/keys/{id}", handle(s.revokePendingKey))
				r.Delete("/api-keys/{id}", handle(s.revokePendingAPIKey))
			})

			r.Group(func(r chi.Router) {
				r.Use(require(auth.EditSettings))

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
	done := make(chan struct{})

	context.AfterFunc(ctx, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		srv.Shutdown(ctx)
		close(done)
	})

	log.Printf("listening on http://%s", addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-done
	return nil
}

func newMux(aio http.Handler) *http.ServeMux {
	m := http.NewServeMux()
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
