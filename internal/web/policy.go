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

	return render(w, r, ui.Policy(data))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SavePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return s.policyPage(w, r)
}
