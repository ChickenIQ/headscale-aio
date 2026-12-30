package web

import (
	"errors"
	"net/http"
	"syscall"

	"github.com/chickeniq/headscale-aio/internal/backend"
)

const (
	streamType    = "text/vnd.turbo-stream.html"
	RestartSignal = syscall.SIGUSR1
)

var (
	errLimited = errors.New("too many requests, try again later")
	errInvalid = errors.New("invalid input")
)

type handler func(http.ResponseWriter, *http.Request) error

type server struct {
	backend *backend.Backend
}
