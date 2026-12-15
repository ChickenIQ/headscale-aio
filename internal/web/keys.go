package web

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
)

func (s *server) keysPage(w http.ResponseWriter, r *http.Request) error {
	a := currentAccount(r)
	userID := a.UserID
	if a.IsAdmin() {
		userID = ""
	}

	keys, err := s.hs.FetchKeys(r.Context(), userID)
	if err != nil {
		return err
	}

	users, err := s.fetchAccounts(r)
	if err != nil {
		return err
	}

	return render(w, r, ui.Keys(keys, users, s.hs.Config.Node.DeviceApproval))
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	tags := splitTags(r.FormValue("tags"))
	if len(tags) > 0 && !currentAccount(r).IsAdmin() {
		return errDenied
	}

	days, err := strconv.Atoi(r.FormValue("days"))
	if err == nil && days == 0 {
		days = 36500
	}

	opts := hs.KeyOptions{
		Preapproved: r.FormValue("preapproved") != "" && currentAccount(r).IsAdmin(),
		Expiry:      time.Duration(min(max(days, 1), 36500)) * 24 * time.Hour,
		Description: strings.TrimSpace(r.FormValue("description")),
		Ephemeral:   r.FormValue("ephemeral") != "",
		Reusable:    r.FormValue("reusable") != "",
		Tags:        tags,
	}

	if len(tags) == 0 {
		opts.UserID = selectedUserID(r)
	}

	key, err := s.hs.CreateKey(r.Context(), opts)
	if err != nil {
		return err
	}

	return render(w, r, ui.Secret(key, s.hs.JoinCommand(key)))
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request) error {
	k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	if !currentAccount(r).CanManage(k.Owner) {
		return errDenied
	}

	if err := s.hs.DeleteKey(r.Context(), k.Id); err != nil {
		return err
	}

	return s.keysPage(w, r)
}
