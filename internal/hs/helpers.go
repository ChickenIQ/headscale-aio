package hs

import (
	"errors"
	"fmt"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
)

func OwnerID(o v0.UserOrTags) string {
	u, _ := o.GetOrEmpty().User.Get()
	return u.Id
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

func hasStatus(err error, code int) bool {
	re, ok := errors.AsType[*v0.ResponseError](err)
	return ok && re.Response != nil && re.Response.StatusCode == code
}
