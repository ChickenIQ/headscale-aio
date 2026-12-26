package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/common"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func (s *server) findOwner(id string) (auth.Account, error) {
	a, err := s.auth.Find(id)
	if errors.Is(err, auth.ErrNoUser) {
		return auth.Account{}, nil
	}

	return a, err
}

func (s *server) formOwner(r *http.Request) (auth.Account, error) {
	return s.findOwner(formUserID(r))
}

func (s *server) formRole(r *http.Request) (auth.Account, error) {
	role := auth.Role(r.FormValue("role"))
	if !role.IsValid() {
		return auth.Account{}, errDenied
	}

	return auth.Account{Role: role}, nil
}

func (s *server) pathAccount(r *http.Request) (auth.Account, error) {
	return s.auth.Find(pathID(r))
}

func (s *server) nodeOwner(r *http.Request) (auth.Account, error) {
	n, err := s.hs.FetchNode(r.Context(), pathID(r))
	if err != nil {
		return auth.Account{}, err
	}

	return s.findOwner(common.OwnerID(n.Owner))
}

func (s *server) keyOwner(r *http.Request) (auth.Account, error) {
	k, err := s.hs.FetchKey(r.Context(), pathID(r))
	if err != nil {
		return auth.Account{}, err
	}

	return s.findOwner(common.OwnerID(k.Owner))
}

func (s *server) registrationOwner(r *http.Request) (auth.Account, error) {
	if _, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), api.AuthRequestKindRegistration); err != nil {
		return auth.Account{}, err
	}

	return caller(r).Account, nil
}

func (s *server) sshCheckOwner(r *http.Request) (auth.Account, error) {
	req, err := s.hs.FetchAuthRequest(r.Context(), pathID(r), api.AuthRequestKindSshCheck)
	if err != nil {
		return auth.Account{}, err
	}

	src, err := req.Source.Get()
	if err != nil {
		return auth.Account{}, err
	}

	n, err := s.hs.FetchNode(r.Context(), src.Id)
	if err != nil {
		return auth.Account{}, err
	}

	return s.findOwner(common.OwnerID(n.Owner))
}

func (s *server) formAccount(r *http.Request) (auth.Account, error) {
	acc, err := s.auth.FromHash(common.Hash(strings.TrimSpace(r.FormValue("token"))))
	if errors.Is(err, auth.ErrNoUser) {
		return auth.Account{}, errToken
	}

	return acc, err
}
