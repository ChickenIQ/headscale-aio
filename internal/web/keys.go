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

	return s.render(w, r, http.StatusOK, ui.Keys(keys, users))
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

	return s.keysPage(w, withMessages(r,
		ui.Message{Text: "Auth key created"},
		ui.Message{Text: key, Type: ui.MessageSecret},
		ui.Message{Text: s.hs.JoinCommand(key), Type: ui.MessageSecret},
	))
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

	return s.redirect(w, r, "/ui/keys", "Key revoked")
}
