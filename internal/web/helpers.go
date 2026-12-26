package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/auth"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func render(w http.ResponseWriter, r *http.Request, component templ.Component, opts ...func(*templ.ComponentHandler)) error {
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	templ.Handler(component, opts...).ServeHTTP(w, r)
	return nil
}

func redirect(w http.ResponseWriter, r *http.Request, url string) error {
	http.Redirect(w, r, url, http.StatusSeeOther)
	return nil
}

func currentUser(r *http.Request) auth.User {
	return auth.CurrentUser(r.Context())
}

func resource[T any](r *http.Request) T {
	v, _ := r.Context().Value(ctxKey[T]{}).(T)
	return v
}

func formUserID(r *http.Request) string {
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

func byStatus(a, b api.Node) int {
	rank := func(n api.Node) int {
		switch {
		case n.Expired:
			return 3
		case !n.Approved:
			return 0
		case n.ConnectedToControl:
			return 1
		}

		return 2
	}

	return rank(a) - rank(b)
}
