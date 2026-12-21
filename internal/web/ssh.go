package web

import (
	"context"
	"net/http"
	"time"

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) sshPage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	if s.hs.Config.Node.DeviceApproval && !currentAccount(r).Role.AtLeast(accounts.Manager) {
		return errDenied
	}

	user := r.FormValue("user")
	if user == "" || len(n.Addresses) == 0 {
		return redirect(w, r, "/ui/nodes/"+n.Id)
	}

	if err := s.deleteOldConsoles(r.Context(), currentAccount(r).UserID); err != nil {
		return err
	}

	key, err := s.hs.CreateKey(r.Context(), api.CreateAuthKeyBody{
		Expiry:      new(time.Now().Add(5 * time.Minute)),
		UserId:      new(currentAccount(r).UserID),
		Description: new(internalDescription),
		Ephemeral:   new(true),
		Preapproved: new(true),
	})
	if err != nil {
		return err
	}

	w.Header().Set("Cache-Control", "no-store")
	return render(w, r, ui.SSH(n, user, key))
}

func (s *server) deleteOldConsoles(ctx context.Context, userID string) error {
	keys, err := s.hs.FetchKeys(ctx, userID)
	if err != nil {
		return err
	}

	internal := map[string]bool{}
	for _, k := range keys {
		if k.Description != internalDescription {
			continue
		}

		internal[k.Id] = true
		if k.State != api.AuthKeyStateUsed && k.State != api.AuthKeyStateExpired {
			continue
		}

		if err := s.hs.DeleteKey(ctx, k.Id); err != nil {
			return err
		}
	}

	nodes, err := s.hs.FetchNodes(ctx)
	if err != nil {
		return err
	}

	for _, n := range nodes {
		if !internal[n.AuthKeyId.GetOrEmpty()] || n.ConnectedToControl {
			continue
		}

		if err := s.hs.DeleteNode(ctx, n.Id); err != nil {
			return err
		}
	}

	return nil
}
