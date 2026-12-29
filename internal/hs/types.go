package hs

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/store"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

var (
	ErrNameTaken = errors.New("a user with this username already exists")
	ErrNotFound  = errors.New("not found")
)

const InternalKeyDescription = "__internal__"

type Headscale struct {
	v2     *v2.ClientWithResponses
	v0     *v0.ClientWithResponses
	hs     *hscontrol.Headscale
	config *types.Config

	ready   chan struct{}
	stopped chan struct{}
	*store.Store
}
