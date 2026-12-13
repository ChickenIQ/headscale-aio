package web

import (
	"errors"
	"net/http"

	"github.com/alexedwards/scs/v2"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/store"
)

var (
	errToken    = errors.New("this token is not valid")
	errDenied   = errors.New("not allowed")
	errNotFound = errors.New("not found")
)

type handler func(http.ResponseWriter, *http.Request) error

type server struct {
	sm      *scs.SessionManager
	ac      *store.Store
	hs      *hs.Headscale
	restart func()
}
