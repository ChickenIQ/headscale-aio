package web

import (
	"cmp"
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/httprate"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/realclientip/realclientip-go"
)

func rateLimit(cfg *types.Config) func(http.Handler) http.Handler {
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
	})
}
