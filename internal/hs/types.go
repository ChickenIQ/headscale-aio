package hs

import (
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"
)

var ExitRoutes = []string{"0.0.0.0/0", "::/0"}

const (
	defaultNodeExpiry       = 180 * 24 * time.Hour
	PlaceholderURL          = "http://127.0.0.1"
	pageSize          int64 = 1000
)

type Headscale struct {
	Client     *api.ClientWithResponses
	Config     *types.Config
	app        *hscontrol.Headscale
	ConfigPath string
}

type KeyOptions struct {
	Expiry      time.Duration
	Tags        []string
	Description string
	UserID      string
	Reusable    bool
	Ephemeral   bool
	Preapproved bool
}
