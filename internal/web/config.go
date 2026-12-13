package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.FetchConfig()
	if err != nil {
		return err
	}

	return s.render(w, r, http.StatusOK, ui.Config(data))
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	data := r.FormValue("data")
	if err := s.hs.SaveConfig(data); err != nil {
		return s.render(w, withMessages(r, errMessage(err)), http.StatusUnprocessableEntity, ui.Config(data))
	}
	defer s.restart()

	return s.render(w, r, http.StatusOK, ui.Restarting())
}
