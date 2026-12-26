package backend

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/tailscale/hujson"
	"tailscale.com/atomicfile"
)

func (b *Backend) ReadConfig() (string, error) {
	data, err := os.ReadFile(filepath.Join(b.dir, "config.hujson"))
	return string(data), err
}

func (b *Backend) WriteConfig(data string) error {
	cfg, err := b.loadConfig(data)
	if err != nil {
		return err
	}

	var report strings.Builder
	if err := config.CheckAll(&report, cfg, "config.hujson", nil); err != nil {
		return fmt.Errorf("%w\n%s", err, report.String())
	}

	return atomicfile.WriteFile(filepath.Join(b.dir, "config.hujson"), []byte(common.FormatHuJson(data)), 0o600)
}

func (b *Backend) loadConfig(data string) (*types.Config, error) {
	managed := b.managed()
	env := os.Environ()

	for key, value := range managed {
		env = append(env, "HEADSCALE_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_"))+"="+value)
	}

	c, err := config.CheckConfigData("config.hujson", ".hujson", []byte(data), env)
	if err != nil {
		return nil, err
	}

	v, err := hujson.Parse([]byte(data))
	if err != nil {
		return nil, err
	}

	var errs []error
	for _, key := range slices.Sorted(maps.Keys(managed)) {
		if v.Find("/"+strings.ReplaceAll(key, ".", "/")) != nil {
			errs = append(errs, fmt.Errorf("%s is managed by aio", key))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	c.Config.ConfigDir = b.dir
	return c.Config, nil
}

func (b *Backend) managed() map[string]string {
	return map[string]string{
		"derp.server.private_key_path": filepath.Join(b.dir, "derp.key"),
		"noise.private_key_path":       filepath.Join(b.dir, "noise.key"),
		"database.sqlite.path":         filepath.Join(b.dir, "hs.db"),
		"policy.path":                  filepath.Join(b.dir, "policy.hujson"),
		"tailsql.state_dir":            filepath.Join(b.dir, "tailsql"),
		"tls.acme.cache_dir":           filepath.Join(b.dir, "cache"),
		"unix_socket":                  filepath.Join(b.dir, "hs.sock"),
		"unix_socket_permission":       "0600",
		"listen_addr":                  "127.0.0.1:0",
		"database.type":                "sqlite",
		"check_updates":                "false",
		"policy.mode":                  "file",
		"oidc.issuer":                  `""`,
		"cli.api_key":                  `""`,
	}
}
