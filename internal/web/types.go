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
	errChanged  = errors.New("this page is out of date, reload it and try again")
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
