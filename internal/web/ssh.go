package web

import (
	"net/http"
	"time"

	"github.com/chickeniq/headscale-aio/internal/web/ui"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) sshPage(w http.ResponseWriter, r *http.Request) error {
	n, err := s.hs.FetchNode(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}

	user := r.FormValue("user")
	if user == "" || len(n.Addresses) == 0 {
		return redirect(w, r, "/ui/nodes/"+n.Id)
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
