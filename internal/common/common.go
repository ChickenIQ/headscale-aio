package common

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/tailscale/hujson"
)

func OwnerID(o api.UserOrTags) string {
	u, _ := o.GetOrEmpty().User.Get()
	return u.Id
}

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func FormatHuJson(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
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
