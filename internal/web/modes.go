package web

import (
	"context"
	"crypto/subtle"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/store"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/chi/v5"
)

func RunSetup(ctx context.Context, addr string, b *backend.Backend) error {
	token := auth.NewToken()
	bar := strings.Repeat("=", 72)
	log.Printf("\n%s\n\n  Open /aio/setup and enter this setup token:\n\n  %s\n\n%s", bar, token, bar)

	var mu sync.Mutex
	var used bool
	setup := func(w http.ResponseWriter, r *http.Request) error {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(r.FormValue("token"))), []byte(token)) != 1 {
			return auth.ErrToken
		}

		mu.Lock()
		defer mu.Unlock()

		if used {
			return auth.ErrNotFound
		}

		data, err := b.Store().ReadConfig()
		if err != nil {
			return err
		}

		data, err = store.Patch(data, "/server_url", strings.TrimSpace(r.FormValue("server_url")))
		if err != nil {
			return err
		}

		if err := b.Store().WriteConfig(data); err != nil {
			return err
		}

		ctx := auth.WithAccount(r.Context(), auth.Account{Role: auth.Admin})
		users, err := b.FetchUsers(ctx)
		if err != nil {
			return err
		}

		id := ""
		name := strings.TrimSpace(r.FormValue("name"))
		if i := slices.IndexFunc(users, func(u backend.User) bool { return u.User.Id != "" && u.Name == name }); i >= 0 {
			id = users[i].Id
		}

		if id == "" {
			a, _, err := b.CreateUser(ctx, name, auth.Admin)
			if err != nil {
				return err
			}

			id = a.Id
		}

		if _, err := b.FixUser(ctx, id, name, auth.Admin); err != nil {
			return err
		}

		if err := b.SetUserRole(ctx, id, auth.Admin); err != nil {
			return err
		}

		secret, err := b.ResetToken(ctx, id)
		if err != nil {
			return err
		}

		if err := b.Auth().Login(r.Context(), secret); err != nil {
			return err
		}

		used = true
		defer sendRestart()
		os.Unsetenv("AIO_FORCE_SETUP")
		return render(w, r, ui.Secret(secret))
	}

	r := newRouter()
	r.Use(b.Auth().LoadAndSave)
	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/setup"))
		r.Get("/setup", static(ui.Setup()))
		r.Post("/setup", handle(setup))
	})

	m := newMux(r)
	m.Handle("/", b.HTTPHandler())
	m.Handle("GET /{$}", redirectTo("/aio/setup"))

	return serve(ctx, addr, m)
}

func RunRecovery(ctx context.Context, addr string, st *store.Store, a *auth.Auth, failure error) error {
	if !a.HasAdmin() {
		return failure
	}

	login := func(w http.ResponseWriter, r *http.Request) error {
		if err := a.Login(r.Context(), r.FormValue("token")); err != nil {
			return err
		}

		return redirect(w, r, "/aio/recovery")
	}

	logout := func(w http.ResponseWriter, r *http.Request) error {
		if err := a.Destroy(r.Context()); err != nil {
			return err
		}

		return redirect(w, r, "/aio/login")
	}

	page := func(w http.ResponseWriter, r *http.Request) error {
		if !auth.CurrentAccount(r.Context()).AtLeast(auth.Admin) {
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
	r.Use(loadAccount(a))

	r.Route("/aio", func(r chi.Router) {
		r.Get("/*", redirectTo("/aio/recovery"))
		r.Post("/login", handle(login))
		r.Get("/login", static(ui.Login()))

		r.Group(func(r chi.Router) {
			r.Use(require(auth.Viewer))
			r.Post("/logout", handle(logout))

			r.Get("/recovery", handle(page))
			r.With(require(auth.Admin)).Put("/recovery", handle(fix))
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
