package web

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/store"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func RunSetup(ctx context.Context, addr string, h *hs.Headscale, a *auth.Store) error {
	s := &server{hs: h, auth: a}
	token := auth.NewToken()
	bar := strings.Repeat("=", 72)
	log.Printf("\n%s\n\n  Open /aio/setup and enter this setup token:\n\n  %s\n\n%s", bar, token, bar)

	var mu sync.Mutex
	var done bool
	setup := func(w http.ResponseWriter, r *http.Request) error {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(r.FormValue("token"))), []byte(token)) != 1 {
			return errToken
		}

		mu.Lock()
		defer mu.Unlock()

		if done {
			return hs.ErrNotFound
		}

		data, err := h.ReadConfig()
		if err != nil {
			return err
		}

		data, err = store.Patch(data, "/server_url", strings.TrimSpace(r.FormValue("server_url")))
		if err != nil {
			return err
		}

		if err := h.WriteConfig(data); err != nil {
			return err
		}

		secret, err := s.setupAdmin(r.Context(), strings.TrimSpace(r.FormValue("name")))
		if err != nil {
			return err
		}

		if err := a.Renew(r.Context(), auth.Hash(secret)); err != nil {
			return err
		}

		done = true
		defer sendRestart()
		os.Unsetenv("AIO_FORCE_SETUP")
		return render(w, r, ui.Secret(secret))
	}

	r := newRouter()
	r.Use(a.LoadAndSave)
	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/setup"))
		r.Get("/setup", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, ui.Setup()) }))
		r.Post("/setup", handle(setup))
	})

	m := newMux(r)
	m.Handle("/", h.HTTPHandler())
	m.Handle("GET /{$}", redirectTo("/aio/setup"))

	return serve(ctx, addr, m)
}

func (s *server) setupAdmin(ctx context.Context, name string) (string, error) {
	users, err := s.hs.FetchUsers(ctx)
	if err != nil {
		return "", err
	}

	i := slices.IndexFunc(users, func(u v0.User) bool { return u.Name == name })
	if i < 0 {
		_, secret, err := s.addUser(ctx, name, auth.Admin)
		return secret, err
	}

	id := users[i].Id
	if _, err := s.auth.Find(id); errors.Is(err, auth.ErrNoUser) {
		_, secret, err := s.auth.Create(id, auth.Admin)
		return secret, err
	}

	if err := s.auth.SetRole(id, auth.Admin); err != nil {
		return "", err
	}

	return s.auth.NewToken(id)
}

func RunRecovery(ctx context.Context, addr string, st *store.Store, a *auth.Store, failure error) error {
	if !a.HasAdmin() {
		return failure
	}

	s := &server{auth: a}

	page := func(w http.ResponseWriter, r *http.Request) error {
		if !caller(r).Can(auth.EditSettings) {
			return render(w, r, ui.Unavailable())
		}

		config, err := st.ReadConfig()
		if err != nil {
			return err
		}

		policy, err := st.ReadPolicy()
		if err != nil {
			return err
		}

		return render(w, r, ui.Recovery(failure.Error(), config, policy))
	}

	fix := func(w http.ResponseWriter, r *http.Request) error {
		if err := st.WritePolicy(r.FormValue("policy")); err != nil {
			return err
		}

		if err := st.WriteConfig(r.FormValue("config")); err != nil {
			return err
		}

		return restart(w, r)
	}

	r := newRouter()
	r.Use(a.LoadAndSave)
	r.Use(sessionLoader(a.FromSession))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/recovery"))
		r.Post("/login", handle(s.login))
		r.Get("/login", handle(func(w http.ResponseWriter, r *http.Request) error { return render(w, r, ui.Login()) }))

		r.Group(func(r chi.Router) {
			r.Use(require(auth.View))
			r.Post("/logout", handle(s.logout))

			r.Get("/recovery", handle(page))
			r.With(require(auth.EditSettings)).Put("/recovery", handle(fix))
		})
	})

	m := newMux(r)
	m.Handle("/", redirectTo("/aio/recovery"))
	log.Printf("recovery mode: %v", failure)

	if _, err := st.LoadConfig(); err == nil {
		log.Print("restarting in 30 seconds to try again")
		time.AfterFunc(30*time.Second, sendRestart)
	}

	return serve(ctx, addr, m)
}
