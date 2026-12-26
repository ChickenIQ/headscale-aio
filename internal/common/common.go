package common

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"syscall"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/tailscale/hujson"
)

func NewToken() string {
	return "hsaio_" + rand.Text() + rand.Text()
}

func Hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func OwnerID(o api.UserOrTags) string {
	u, _ := o.GetOrEmpty().User.Get()
	return u.Id
}

func Restart() {
	syscall.Kill(os.Getpid(), RestartSignal)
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
