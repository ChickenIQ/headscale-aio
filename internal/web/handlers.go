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
	"github.com/chickeniq/headscale-aio/internal/page"
	"github.com/go-chi/httprate"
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

func configLoader(config func() types.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(page.WithConfig(r.Context(), config())))
		})
	}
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

func requireFor(p auth.Permission, owner func(*http.Request) (auth.Account, error)) func(http.Handler) http.Handler {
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

func redirectTo(url string) http.HandlerFunc {
	return http.RedirectHandler(url, http.StatusFound).ServeHTTP
}

func handle(fn handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			renderError(w, r, err)
		}
	}
}
