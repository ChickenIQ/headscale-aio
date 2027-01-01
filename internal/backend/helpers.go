package backend

import (
	"context"
	"errors"
	"fmt"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
)

func (b *Backend) canHandleRequest(ctx context.Context, req *v0.AuthRequest) error {
	actor := auth.CurrentAccount(ctx)
	if req.Kind == v0.AuthRequestKindRegistration {
		if !actor.AtLeast(auth.Member) {
			return auth.ErrDenied
		}

		return nil
	}

	src, err := req.Source.Get()
	if err != nil {
		return err
	}

	n, err := b.fetchNode(ctx, src.Id)
	if err != nil {
		return err
	}

	if !actor.CanAccess(n.Owner.GetOrEmpty().User.GetOrEmpty().Id) {
		return auth.ErrDenied
	}

	return nil
}

func (b *Backend) canUpdateNode(ctx context.Context, id string) error {
	actor := auth.CurrentAccount(ctx)
	if !actor.AtLeast(auth.Member) {
		return auth.ErrDenied
	}

	n, err := b.fetchNode(ctx, id)
	if err != nil {
		return err
	}

	if !actor.CanAccess(n.Owner.GetOrEmpty().User.GetOrEmpty().Id) {
		return auth.ErrDenied
	}

	return nil
}

func (b *Backend) waitReady(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-b.stopped:
		return errors.New("headscale stopped")
	case <-b.ready:
		return nil
	}
}

func value[T any](res interface{ Result() (T, error) }, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}

	return res.Result()
}

func check[T any](res interface{ Result() (T, error) }, err error) error {
	_, err = value(res, err)
	return err
}

func json200[T any](res interface {
	GetJSON200() *T
	Status() string
}, err error) (*T, error) {
	if err != nil {
		return nil, err
	}

	if res.GetJSON200() == nil {
		return nil, fmt.Errorf("headscale: %s", res.Status())
	}

	return res.GetJSON200(), nil
}

func empty(res interface{ Err() error }, err error) error {
	if err != nil {
		return err
	}

	return res.Err()
}

func hasCode(err error, code v0.ProblemCode) bool {
	re, ok := errors.AsType[*v0.ResponseError](err)
	return ok && re.Problem != nil && re.Problem.Code == code
}

func newNode(n v0.Node, d v2.Device) Node {
	return Node{
		Node:         n,
		Distro:       d.Distro,
		Connectivity: d.ClientConnectivity,
		ShieldsUp:    d.BlocksIncomingConnections,
		SSH:          d.SshEnabled != nil && *d.SshEnabled,
	}
}
