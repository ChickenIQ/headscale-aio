package backend

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/auth"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

var (
	ErrNameTaken = errors.New("a user with this username already exists")
	ErrNotFound  = errors.New("not found")
)

const InternalKeyDescription = "__internal__"

type Backend struct {
	v2     *apiv2.ClientWithResponses
	v0     *api.ClientWithResponses
	hs     *hscontrol.Headscale
	config *types.Config
	auth   *auth.Store
	dir    string
}
