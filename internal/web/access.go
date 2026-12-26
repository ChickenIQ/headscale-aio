package web

import (
	"fmt"
	"net/http"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func isOwnSSHCheck(r *http.Request) error {
	n := resource[*api.Node](r)
	if common.OwnerID(n.Owner) != currentUser(r).ID {
		return fmt.Errorf("%w: only the owner of %s can allow this", errDenied, n.Name)
	}

	return nil
}

func canApproveNode(r *http.Request) error {
	a, owner := currentUser(r), resource[auth.Account](r)
	if a.IsAdmin() {
		return nil
	}

	if a.Role != auth.Manager || owner.ID == "" || owner.Role == auth.Admin {
		return errDenied
	}

	return nil
}

func canManageNode(r *http.Request) error {
	if !currentUser(r).CanManage(common.OwnerID(resource[*api.Node](r).Owner)) {
		return errDenied
	}

	return nil
}

func isRegistration(r *http.Request) error {
	if resource[*api.AuthRequest](r).Kind != api.AuthRequestKindRegistration {
		return backend.ErrNotFound
	}

	return nil
}

func canViewKey(r *http.Request) error {
	k, a := resource[*api.AuthKey](r), currentUser(r)
	if !a.IsAdmin() && common.OwnerID(k.Owner) != a.ID {
		return errDenied
	}

	return nil
}

func canManageKey(r *http.Request) error {
	if !currentUser(r).CanManage(common.OwnerID(resource[*api.AuthKey](r).Owner)) {
		return errDenied
	}

	return nil
}

func canViewUser(r *http.Request) error {
	if resource[auth.Account](r).ID == currentUser(r).ID {
		return nil
	}

	return canManageUser(r)
}

func canManageUser(r *http.Request) error {
	if !currentUser(r).CanManageRole(resource[auth.Account](r).Role) {
		return errDenied
	}

	return nil
}
