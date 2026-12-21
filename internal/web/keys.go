package web

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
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

	keys = slices.DeleteFunc(keys, func(k api.AuthKey) bool {
		return k.Description == internalDescription
	})

	users, err := s.fetchAccounts(r)
	if err != nil {
		return err
	}

	var tags []api.Tag
	if a.IsAdmin() {
		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, ui.Keys(keys, users, tags, s.hs.Config.Node.DeviceApproval))
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	// Admin only until hs exposes tag owners
	if len(tags) > 0 && !currentAccount(r).IsAdmin() {
		return errDenied
	}

	description := strings.TrimSpace(r.FormValue("description"))
	if description == internalDescription {
		return errDenied
	}

	days, err := strconv.Atoi(r.FormValue("days"))
	if err == nil && days == 0 {
		days = 36500
	}

	body := api.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(time.Duration(min(max(days, 1), 36500)) * 24 * time.Hour)),
		Preapproved: new(r.FormValue("preapproved") != "" && currentAccount(r).IsAdmin()),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		UserId:      new(selectedUserID(r)),
		Description: new(description),
	}

	if len(tags) > 0 {
		body.Tags, body.UserId = &tags, nil
	}

	key, err := s.hs.CreateKey(r.Context(), body)
	if err != nil {
		return err
	}

	return render(w, r, ui.KeySecret(key, s.hs.Config.ServerURL))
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
