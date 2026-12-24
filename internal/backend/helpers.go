package backend

import (
	"errors"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
)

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

func empty(res interface{ Err() error }, err error) error {
	if err != nil {
		return err
	}

	return res.Err()
}

func orNil(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func ifMatch(revision string) *string {
	if revision == "" {
		return nil
	}

	return new(`"` + revision + `"`)
}

func hasStatus(err error, code int) bool {
	re, ok := errors.AsType[*api.ResponseError](err)
	return ok && re.Response != nil && re.Response.StatusCode == code
}
