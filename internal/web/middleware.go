package web

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	"github.com/go-chi/httprate"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/realclientip/realclientip-go"
)

func contextDetacher(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func formParser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			renderError(w, r, fmt.Errorf("%w: %w", errInvalid, err))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func sessionLoader(fetch func(context.Context) (auth.User, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, err := fetch(r.Context())
			if errors.Is(err, auth.ErrNoUser) {
				next.ServeHTTP(w, r)
				return
			}

			if err != nil {
				renderError(w, r, err)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), u)))
		})
	}
}

func require(p auth.Permission) func(http.Handler) http.Handler {
	return requireFor(p, nil)
}

func requireFor(p auth.Permission, owner func(*http.Request) (auth.User, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := caller(r)
			if !u.IsValid() {
				http.Redirect(w, r, "/aio/login", http.StatusSeeOther)
				return
			}

			allowed := u.Can(p)
			if owner != nil {
				o, err := owner(r)
				if err != nil {
					renderError(w, r, err)
					return
				}

				allowed = u.CanFor(p, o)
			}

			if !allowed {
				renderError(w, r, errDenied)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func rateLimiter(cfg types.Config) func(http.Handler) http.Handler {
	limit := cfg.API.RateLimit
	if limit.Requests <= 0 {
		return func(next http.Handler) http.Handler { return next }
	}

	var proxies []net.IPNet
	for _, p := range cfg.TrustedProxies {
		proxies = append(proxies, net.IPNet{IP: p.Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())})
	}

	xff := realclientip.Must(realclientip.NewRightmostTrustedRangeStrategy("X-Forwarded-For", proxies))

	return httprate.LimitBy(limit.Requests, limit.Window, func(r *http.Request) (string, error) {
		ip := realclientip.RemoteAddrStrategy{}.ClientIP(nil, r.RemoteAddr)
		if slices.ContainsFunc(proxies, func(n net.IPNet) bool { return n.Contains(net.ParseIP(ip)) }) {
			ip = cmp.Or(xff.ClientIP(r.Header, r.RemoteAddr), ip)
		}

		ip, _, _ = strings.Cut(ip, "%")
		return httprate.CanonicalizeIP(ip), nil
	}, httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) { renderError(w, r, errLimited) }))
}

func (s *server) configLoader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(ui.WithConfig(r.Context(), s.hs.RunningConfig())))
	})
}

func (s *server) findOwner(id string) (auth.User, error) {
	a, err := s.auth.Find(id)
	if errors.Is(err, auth.ErrNoUser) {
		return auth.User{}, nil
	}

	return a, err
}

func (s *server) findTagOwner(r *http.Request, o v0.UserOrTags) (auth.User, error) {
	a := caller(r)
	if s.hs.OwnsTags(a.Id, o.GetOrEmpty().Tags) {
		return a, nil
	}

	return s.findOwner(hs.OwnerID(o))
}

func (s *server) fetchTags(r *http.Request) ([]v0.Tag, error) {
	a := caller(r)
	if a.CanForAll(auth.ManageTags) {
		return s.hs.FetchTags(r.Context())
	}

	return s.hs.FetchOwnedTags(r.Context(), a.Id)
}

func (s *server) formOwner(r *http.Request) (auth.User, error) {
	return s.auth.Find(formUserID(r))
}

func (s *server) formRole(r *http.Request) (auth.User, error) {
	role := auth.Role(r.FormValue("role"))
	if !role.IsValid() {
		return auth.User{}, errDenied
	}

	return auth.User{Role: role}, nil
}

func (s *server) pathUser(r *http.Request) (auth.User, error) {
	return s.auth.Find(pathID(r))
}

func (s *server) nodeOwner(r *http.Request) (auth.User, error) {
	n, err := s.hs.FetchNode(r.Context(), pathID(r))
	if err != nil {
		return auth.User{}, err
	}

	return s.findTagOwner(r, n.Owner)
}

func (s *server) keyOwner(r *http.Request) (auth.User, error) {
	k, err := s.hs.FetchKey(r.Context(), pathID(r))
	if err != nil {
		return auth.User{}, err
	}

	return s.findTagOwner(r, k.Owner)
}

func (s *server) registrationOwner(r *http.Request) (auth.User, error) {
	if _, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), v0.AuthRequestKindRegistration); err != nil {
		return auth.User{}, err
	}

	return caller(r), nil
}

func (s *server) sshCheckOwner(r *http.Request) (auth.User, error) {
	req, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), v0.AuthRequestKindSshCheck)
	if err != nil {
		return auth.User{}, err
	}

	src, err := req.Source.Get()
	if err != nil {
		return auth.User{}, err
	}

	n, err := s.hs.FetchNode(r.Context(), src.Id)
	if err != nil {
		return auth.User{}, err
	}

	return s.findOwner(hs.OwnerID(n.Owner))
}
