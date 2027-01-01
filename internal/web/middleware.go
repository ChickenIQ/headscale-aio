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
	"github.com/go-chi/httprate"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/realclientip/realclientip-go"
)

func loadSession(a *auth.Auth) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return a.LoadAndSave(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ac, err := a.FromSession(r.Context())
			if errors.Is(err, auth.ErrNotFound) {
				next.ServeHTTP(w, r)
				return
			}

			if err != nil {
				renderError(w, r, err)
				return
			}

			next.ServeHTTP(w, r.WithContext(auth.WithAccount(r.Context(), ac)))
		}))
	}
}

func prepare(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		defer cancel()

		r = r.WithContext(ctx)
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := r.ParseForm(); err != nil {
			renderError(w, r, fmt.Errorf("%w: %w", errInvalid, err))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func require(min auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := auth.CurrentAccount(r.Context())
			if !u.AtLeast(auth.Viewer) {
				http.Redirect(w, r, "/aio/login", http.StatusSeeOther)
				return
			}

			if !u.AtLeast(min) {
				renderError(w, r, auth.ErrDenied)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func rateLimit(cfg types.Config) func(http.Handler) http.Handler {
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
