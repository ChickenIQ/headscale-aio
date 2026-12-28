package hs

import (
	"encoding/json"
	"errors"
	"fmt"

	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/tailscale/hujson"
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

func formatHuJson(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
}

func flatten(prefix string, m map[string]any, keys map[string]bool) {
	for k, v := range m {
		if child, ok := v.(map[string]any); ok {
			flatten(prefix+k+".", child, keys)
			continue
		}

		keys[prefix+k] = true
	}
}

func PatchHuJson(data, path string, value any) (string, error) {
	v, err := hujson.Parse([]byte(data))
	if err != nil {
		return "", err
	}

	ops, err := json.Marshal([]map[string]any{{"op": "add", "path": path, "value": value}})
	if err != nil {
		return "", err
	}

	if err := v.Patch(ops); err != nil {
		return "", err
	}

	return string(v.Pack()), nil
}
