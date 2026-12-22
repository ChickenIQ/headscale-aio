package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/page"
)

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.FetchConfig()
	if err != nil {
		return err
	}

	return render(w, r, page.Config(data, s.hs.Config.ServerURL))
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.SaveConfig(r.FormValue("data")); err != nil {
		return err
	}
	defer s.restart()

	return render(w, r, page.Restarting())
}
