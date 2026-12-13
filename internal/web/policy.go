package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.FetchPolicy(r.Context())
	if err != nil {
		return err
	}

	return s.render(w, r, http.StatusOK, ui.Policy(data))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	data := r.FormValue("data")
	if err := s.hs.SavePolicy(r.Context(), data); err != nil {
		return s.render(w, withMessages(r, errMessage(err)), http.StatusUnprocessableEntity, ui.Policy(data))
	}

	return s.redirect(w, r, "/ui/policy", "Policy saved")
}
