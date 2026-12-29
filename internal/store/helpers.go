package store

import (
	"encoding/json"

	"github.com/tailscale/hujson"
)

func Patch(data, path string, value any) (string, error) {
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

func Format(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
}
