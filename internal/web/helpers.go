package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func renderStatus(w http.ResponseWriter, r *http.Request, status int, page ui.Page) error {
	var buf bytes.Buffer
	if err := page(r.Context()).Render(&buf); err != nil {
		return err
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")

	if wantsStream(r) {
		w.Header().Set("Content-Type", streamType)
	}

	w.WriteHeader(status)
	buf.WriteTo(w)
	return nil
}

func renderError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	re, ok := errors.AsType[*v0.ResponseError](err)

	switch {
	case ok && re.Response != nil:
		status = re.Response.StatusCode
	case errors.Is(err, auth.ErrToken):
		status = http.StatusUnauthorized
	case errors.Is(err, auth.ErrDenied):
		status = http.StatusForbidden
	case errors.Is(err, errLimited):
		status = http.StatusTooManyRequests
	case errors.Is(err, auth.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, errInvalid), errors.Is(err, auth.ErrUnknownRole):
		status = http.StatusBadRequest
	case errors.Is(err, backend.ErrNameTaken), errors.Is(err, auth.ErrLastAdmin):
		status = http.StatusConflict
	}

	page := ui.Error(err)
	if wantsStream(r) {
		page = ui.ErrorToast(err)
	}

	renderStatus(w, r, status, page)
}

func handle(fn handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			renderError(w, r, err)
		}
	}
}

func render(w http.ResponseWriter, r *http.Request, page ui.Page) error {
	return renderStatus(w, r, http.StatusOK, page)
}

func static(page ui.Page) http.HandlerFunc {
	return handle(func(w http.ResponseWriter, r *http.Request) error {
		return render(w, r, page)
	})
}

func wantsStream(r *http.Request) bool {
	return r.Method != http.MethodGet && strings.Contains(r.Header.Get("Accept"), streamType)
}

func redirect(w http.ResponseWriter, r *http.Request, to string) error {
	http.Redirect(w, r, to, http.StatusSeeOther)
	return nil
}

func redirectTo(to string) http.HandlerFunc {
	return http.RedirectHandler(to, http.StatusFound).ServeHTTP
}

func done(w http.ResponseWriter, r *http.Request) error {
	up := path.Dir(r.URL.Path)
	u, err := url.Parse(r.Referer())
	if err != nil {
		return redirect(w, r, up)
	}

	from := path.Clean(u.Path)
	if !strings.HasPrefix(from, "/aio/") || (r.Method == http.MethodDelete && from == r.URL.Path) {
		return redirect(w, r, up)
	}

	return redirect(w, r, from)
}

func restart(w http.ResponseWriter, r *http.Request) error {
	defer sendRestart()
	return render(w, r, ui.Restarting())
}

func sendRestart() {
	syscall.Kill(os.Getpid(), RestartSignal)
}

func formUserID(r *http.Request) string {
	if !r.Form.Has("user") {
		return auth.CurrentAccount(r.Context()).Id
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
