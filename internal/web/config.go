package web

import (
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/page"
)

func (s *server) configPage(w http.ResponseWriter, r *http.Request) error {
	data, err := s.hs.ReadConfig()
	if err != nil {
		return err
	}

	return render(w, r, page.Config(data, common.Hash(data), s.hs.Config().ServerURL))
}

func (s *server) saveConfig(w http.ResponseWriter, r *http.Request) error {
	if err := checkVersion(r, s.hs.ReadConfig); err != nil {
		return err
	}

	if err := s.hs.WriteConfig(r.FormValue("data")); err != nil {
		return err
	}
	defer restart()

	return render(w, r, page.Restarting())
}
