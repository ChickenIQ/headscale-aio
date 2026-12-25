package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func (s *server) policyPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadPolicy()
	if err != nil {
		return err
	}

	return render(w, r, page.Policy(data, common.Hash(data)))
}

func (s *server) savePolicy(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadPolicy()
	if err != nil {
		return err
	}

	if common.Hash(data) != r.FormValue("version") {
		return errChanged
	}

	if err := s.hs.WritePolicy(r.Context(), r.FormValue("data")); err != nil {
		return err
	}

	return s.policyPage(w, r)
}
