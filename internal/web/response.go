package web

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func render(w http.ResponseWriter, r *http.Request, page templ.Component, opts ...func(*templ.ComponentHandler)) error {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	templ.Handler(page, opts...).ServeHTTP(w, r)
	return nil
}

func redirect(w http.ResponseWriter, r *http.Request, url string) error {
	http.Redirect(w, r, url, http.StatusSeeOther)
	return nil
}

func handleError(w http.ResponseWriter, r *http.Request, err error) {
	render(w, r, ui.Error(message(err)), templ.WithStatus(statusCode(err)))
}
