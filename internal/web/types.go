package web

import (
	"errors"
	"net/http"
	"sync"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
)

var (
	errInvalid = errors.New("invalid input")
	errToken   = errors.New("invalid token")
	errDenied  = errors.New("not allowed")
)

var updateRefusedReasons = map[string]string{
	"updatesNotAllowed": "The node doesn’t allow remote updates. Run tailscale set --auto-update on it.",
	"timeout":           "The node didn’t answer in time.",
	"clientRefused":     "The node refused the update.",
	"notConnected":      "The node is offline.",
}

type handler func(http.ResponseWriter, *http.Request) error

type ctxKey[T any] struct{}

type server struct {
	hs       *backend.Backend
	auth     *auth.Store
	apiKeyMu sync.Mutex
}
