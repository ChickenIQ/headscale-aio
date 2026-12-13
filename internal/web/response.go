package web

import (
	"cmp"
	"net/http"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) render(w http.ResponseWriter, r *http.Request, status int, page templ.Component) error {
	r = withMessages(r,
		ui.Message{Text: s.sm.PopString(r.Context(), "info")},
		ui.Message{Text: s.sm.PopString(r.Context(), "error"), Type: ui.MessageError},
	)

	w.Header().Set("Cache-Control", "no-store")
	templ.Handler(page, templ.WithStatus(status)).ServeHTTP(w, r)
	return nil
}

func withMessages(r *http.Request, messages ...ui.Message) *http.Request {
	return r.WithContext(ui.WithMessages(r.Context(), messages...))
}

func (s *server) redirect(w http.ResponseWriter, r *http.Request, target, msg string) error {
	s.sm.Put(r.Context(), "info", msg)
	http.Redirect(w, r, target, http.StatusSeeOther)
	return nil
}

func (s *server) handleError(w http.ResponseWriter, r *http.Request, err error) {
	if r.Method != http.MethodPost {
		_ = s.render(w, r, statusCode(err), ui.Error(message(err)))
		return
	}

	s.sm.Put(r.Context(), "error", message(err))
	http.Redirect(w, r, cmp.Or(r.Referer(), "/ui/"), http.StatusSeeOther)
}
