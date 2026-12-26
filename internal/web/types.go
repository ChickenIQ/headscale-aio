package web

import (
	"errors"
	"net/http"
	"syscall"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
)

const (
	RestartSignal = syscall.SIGUSR1
	streamType    = "text/vnd.turbo-stream.html"
)

var (
	errLimited = errors.New("too many requests, try again later")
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

type server struct {
	hs   *hs.Headscale
	auth *auth.Store
}
