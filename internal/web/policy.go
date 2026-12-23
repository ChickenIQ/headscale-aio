package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/page"
)

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, etag, err := s.hs.FetchPolicy(r.Context())
	if err != nil {
		return err
	}

	return render(w, r, page.Policy(data, etag))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SavePolicy(r.Context(), r.FormValue("data"), r.FormValue("version")); err != nil {
		return err
	}

	return s.policyPage(w, r)
}
