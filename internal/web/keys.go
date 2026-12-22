package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/accounts"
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

	rank := func(k api.AuthKey) int {
		if k.State == api.AuthKeyStateValid {
			return 0
		}

		return 1
	}

	slices.SortStableFunc(keys, func(a, b api.AuthKey) int { return rank(a) - rank(b) })

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	counts := map[string]int{}
	for _, n := range nodes {
		if id, err := n.AuthKeyId.Get(); err == nil {
			counts[id]++
		}
	}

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

	return render(w, r, ui.Keys(keys, counts, users, tags, s.hs.Config.Node.DeviceApproval))
}

func (s *server) keyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.hs.FetchKey(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	a := currentAccount(r)
	owner, _ := k.Owner.GetOrEmpty().User.Get()
	if k.Description == internalDescription || !a.IsAdmin() && owner.Id != a.UserID {
		return errDenied
	}

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	nodes = slices.DeleteFunc(nodes, func(n api.Node) bool {
		id, _ := n.AuthKeyId.Get()
		return id != k.Id
	})

	slices.SortStableFunc(nodes, byStatus)
	return render(w, r, ui.Key(k, nodes))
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

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	body := api.CreateAuthKeyBody{
		Preapproved: new(r.FormValue("preapproved") != "" && currentAccount(r).Role.AtLeast(accounts.Manager)),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		UserId:      new(selectedUserID(r)),
		Description: new(description),
		Expiry:      expiry,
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

	return s.keyPage(w, r)
}
