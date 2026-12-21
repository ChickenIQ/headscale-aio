package web

import (
	"errors"
	"net/http"
	"sync"

	"github.com/alexedwards/scs/v2"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/store"
)

const internalDescription = "__internal__"

var (
	errInvalid  = errors.New("invalid input")
	errToken    = errors.New("invalid token")
	errDenied   = errors.New("not allowed")
	errNotFound = errors.New("not found")
)

type handler func(http.ResponseWriter, *http.Request) error

type server struct {
	sm      *scs.SessionManager
	ac      *store.Store
	hs      *hs.Headscale
	restart func()

	setupToken string
	setupMu    sync.Mutex
	apiKeyMu   sync.Mutex
}
