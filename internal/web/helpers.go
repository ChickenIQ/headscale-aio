package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/ui"
)

func handle(fn handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			renderError(w, r, err)
		}
	}
}

func render(w http.ResponseWriter, r *http.Request, component templ.Component, opts ...func(*templ.ComponentHandler)) error {
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")

	if wantsStream(r) {
		opts = append(opts, templ.WithContentType(streamType))
	}

	templ.Handler(component, opts...).ServeHTTP(w, r)
	return nil
}

func wantsStream(r *http.Request) bool {
	return r.Method != http.MethodGet && strings.Contains(r.Header.Get("Accept"), streamType)
}

func redirect(w http.ResponseWriter, r *http.Request, url string) error {
	http.Redirect(w, r, url, http.StatusSeeOther)
	return nil
}

func redirectTo(url string) http.HandlerFunc {
	return http.RedirectHandler(url, http.StatusFound).ServeHTTP
}

func back(w http.ResponseWriter, r *http.Request) error {
	return redirect(w, r, path.Dir(r.URL.Path))
}

func stay(w http.ResponseWriter, r *http.Request) error {
	return redirect(w, r, r.URL.Path)
}

func restart(w http.ResponseWriter, r *http.Request) error {
	defer sendRestart()
	return render(w, r, ui.Restarting())
}

func sendRestart() {
	syscall.Kill(os.Getpid(), RestartSignal)
}

func caller(r *http.Request) auth.User {
	return auth.CurrentUser(r.Context())
}

func pathID(r *http.Request) string {
	return r.PathValue("id")
}

func formUserID(r *http.Request) string {
	if !r.Form.Has("user") {
		return caller(r).ID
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

func (s *server) formTags(r *http.Request) ([]string, error) {
	var tags []string
	if v := r.FormValue("tags"); v != "" {
		if err := json.Unmarshal([]byte(v), &tags); err != nil {
			return nil, fmt.Errorf("%w: tags", errInvalid)
		}
	}

	a := caller(r)
	if len(tags) > 0 && !a.CanForAll(auth.ManageTags) && !s.hs.OwnsTags(a.ID, tags) {
		return nil, errDenied
	}

	return tags, nil
}
