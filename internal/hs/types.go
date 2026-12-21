package hs

import (
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

var ExitRoutes = []string{"0.0.0.0/0", "::/0"}

const (
	defaultNodeExpiry = 180 * 24 * time.Hour
	PlaceholderURL    = "http://127.0.0.1"
)

type Headscale struct {
	// Probably removed if every feature moves to V0
	V2         *apiv2.ClientWithResponses
	Client     *api.ClientWithResponses
	app        *hscontrol.Headscale
	Config     *types.Config
	ConfigPath string
}
