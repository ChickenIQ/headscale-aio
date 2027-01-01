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
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
)

func Run(ctx context.Context, addr string, b *backend.Backend) error {
	s := &server{backend: b}

	r := newRouter()
	r.Use(loadSession(b.Auth()))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(ui.WithConfig(r.Context(), b.RunningConfig())))
		})
	})

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/nodes"))

		r.Group(func(r chi.Router) {
			r.Use(rateLimit(b.RunningConfig()))
			r.Get("/login", static(ui.Login()))
			r.Post("/login", handle(s.login))
		})

		r.Group(func(r chi.Router) {
			r.Use(require(auth.Viewer))
			r.Post("/logout", handle(s.logout))

			r.Route("/nodes", func(r chi.Router) {
				r.Get("/", handle(s.nodesPage))
				r.Post("/backfill", handle(s.backfillIPs))

				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", handle(s.nodePage))
					r.Put("/name", handle(s.renameNode))
					r.Post("/expire", handle(s.expireNode))
					r.Post("/update", handle(s.updateNodeClient))
					r.Delete("/", handle(s.deleteNode))
					r.Put("/tags", handle(s.setNodeTags))
					r.Put("/routes", handle(s.setNodeRoutes))
					r.Put("/expiry", handle(s.setNodeExpiry))
					r.Get("/ssh", handle(s.sshPage))
					r.Put("/approval", handle(s.setNodeApproval))
				})
			})

			r.Route("/register/{id}", func(r chi.Router) {
				r.Get("/", handle(s.registerPage))
				r.Post("/", handle(s.registerNode))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/ssh-check/{id}", func(r chi.Router) {
				r.Get("/", handle(s.sshCheckPage))
				r.Post("/", handle(s.approveSSHCheck))
				r.Delete("/", handle(s.rejectRequest))
			})

			r.Route("/keys", func(r chi.Router) {
				r.Get("/", handle(s.keysPage))
				r.Post("/", handle(s.createKey))

				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", handle(s.keyPage))
					r.Delete("/", handle(s.revokeKey))
				})
			})

			r.Route("/users", func(r chi.Router) {
				r.Get("/", handle(s.usersPage))
				r.Post("/", handle(s.createUser))

				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", handle(s.userPage))
					r.Post("/repair", handle(s.repairUser))
					r.Post("/token", handle(s.resetToken))
					r.Put("/role", handle(s.setUserRole))
					r.Put("/name", handle(s.renameUser))
					r.Delete("/", handle(s.deleteUser))
				})
			})

			r.Route("/api-keys", func(r chi.Router) {
				r.Post("/", handle(s.createAPIKey))
				r.Get("/{id}", handle(s.apiKeyPage))
				r.Delete("/{id}", handle(s.revokeAPIKey))
			})

			r.Get("/policy", handle(s.policyPage))
			r.Put("/policy", handle(s.savePolicy))
			r.Get("/config", handle(s.configPage))
			r.Put("/config", handle(s.saveConfig))
		})
	})

	m := newMux(r)
	m.Handle("/", b.HTTPHandler())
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

func newRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Use(http.NewCrossOriginProtection().Handler)
	r.Use(prepare)

	return r
}
