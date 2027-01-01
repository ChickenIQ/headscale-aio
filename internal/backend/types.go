package backend

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/store"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

var ErrNameTaken = errors.New("a user with this username already exists")

const internalDescription = "__internal__"

type Backend struct {
	v2 *v2.ClientWithResponses
	v0 *v0.ClientWithResponses
	hs *hscontrol.Headscale

	config *types.Config
	store  *store.Store
	auth   *auth.Auth

	stopped chan struct{}
	ready   chan struct{}
}

type Node struct {
	Connectivity *v2.ClientConnectivity
	Distro       *v2.Distro
	ShieldsUp    bool
	SSH          bool
	v0.Node
}

type User struct {
	auth.Account
	Id string
	v0.User
}
