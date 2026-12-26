package web

import (
	"net/http"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) keysPage(w http.ResponseWriter, r *http.Request) error {
	a := caller(r)
	all, err := s.fetchUsers(r.Context())
	if err != nil {
		return err
	}

	owners := map[string]auth.Account{}
	for _, u := range all {
		owners[u.ID] = u.Account
	}

	keys, err := s.hs.FetchKeys(r.Context())
	if err != nil {
		return err
	}

	keys = slices.DeleteFunc(keys, func(k v0.AuthKey) bool {
		return !a.CanFor(auth.ViewKeys, owners[auth.OwnerID(k.Owner)])
	})

	rank := func(k v0.AuthKey) int {
		if k.State == v0.AuthKeyStateValid {
			return 0
		}

		return 1
	}

	slices.SortStableFunc(keys, func(a, b v0.AuthKey) int { return rank(a) - rank(b) })

	users := slices.DeleteFunc(all, func(u auth.User) bool { return !a.CanFor(auth.CreateKeys, u.Account) })

	var tags []v0.Tag
	if a.Can(auth.ManageTags) {
		tags, err = s.hs.FetchTags(r.Context())
		if err != nil {
			return err
		}
	}

	return render(w, r, ui.Keys(keys, users, tags))
}

func (s *server) keyPage(w http.ResponseWriter, r *http.Request) error {
	k, err := s.hs.FetchKey(r.Context(), pathID(r))
	if err != nil {
		return err
	}

	nodes, err := s.hs.FetchNodes(r.Context())
	if err != nil {
		return err
	}

	nodes = slices.DeleteFunc(nodes, func(n v0.Node) bool {
		id, _ := n.AuthKeyId.Get()
		return id != k.Id
	})

	slices.SortStableFunc(nodes, byStatus)
	return render(w, r, ui.Key(k, nodes))
}

func (s *server) createKey(w http.ResponseWriter, r *http.Request) error {
	a := caller(r)
	tags, err := formTags(r)
	if err != nil {
		return err
	}

	// Admin only until hs exposes tag owners
	if len(tags) > 0 && !a.Can(auth.ManageTags) {
		return errDenied
	}

	description := strings.TrimSpace(r.FormValue("description"))
	if description == hs.InternalKeyDescription {
		return errDenied
	}

	expiry, err := formExpiry(r)
	if err != nil {
		return err
	}

	owner, err := s.formOwner(r)
	if err != nil {
		return err
	}

	body := v0.CreateAuthKeyBody{
		Preapproved: new(r.FormValue("preapproved") != "" && a.CanFor(auth.ApproveDevices, owner)),
		Ephemeral:   new(r.FormValue("ephemeral") != ""),
		Reusable:    new(r.FormValue("reusable") != ""),
		UserId:      new(owner.ID),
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

	return render(w, r, ui.KeySecret(key))
}

func (s *server) revokeKey(w http.ResponseWriter, r *http.Request) error {
	if err := s.hs.DeleteKey(r.Context(), pathID(r)); err != nil {
		return err
	}

	return stay(w, r)
}
