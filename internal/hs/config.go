package hs

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/tailscale/hujson"
	"tailscale.com/atomicfile"
)

func (h *Headscale) ReadConfig() (string, error) {
	data, err := os.ReadFile(filepath.Join(h.dir, "config.hujson"))
	return string(data), err
}

func (h *Headscale) CheckConfig(data string) error {
	cfg, err := h.loadConfig(data)
	if err != nil {
		return err
	}

	var report strings.Builder
	if err := config.CheckAll(&report, cfg, "config.hujson", nil); err != nil {
		return fmt.Errorf("%w\n%s", err, report.String())
	}

	return nil
}

func (h *Headscale) WriteConfig(data string) error {
	if err := h.CheckConfig(data); err != nil {
		return err
	}

	return atomicfile.WriteFile(filepath.Join(h.dir, "config.hujson"), []byte(formatHuJson(data)), 0o600)
}

func (h *Headscale) loadConfig(data string) (*types.Config, error) {
	managed := h.managed()
	env := os.Environ()

	for key, value := range managed {
		env = append(env, "HEADSCALE_"+strings.ToUpper(strings.ReplaceAll(key, ".", "_"))+"="+value)
	}

	c, err := config.CheckConfigData("config.hujson", ".hujson", []byte(data), env)
	if err != nil {
		return nil, err
	}

	std, err := hujson.Standardize([]byte(data))
	if err != nil {
		return nil, err
	}

	var raw map[string]any
	if err := json.Unmarshal(std, &raw); err != nil {
		return nil, err
	}

	keys := map[string]bool{}
	flatten("", raw, keys)

	var errs []error
	for _, key := range slices.Sorted(maps.Keys(managed)) {
		if keys[key] {
			errs = append(errs, fmt.Errorf("%s is managed by aio", key))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	c.Config.ConfigDir = h.dir
	return c.Config, nil
}

func (h *Headscale) managed() map[string]string {
	return map[string]string{
		"policy.path":                  filepath.Join(h.dir, "policy.hujson"),
		"noise.private_key_path":       filepath.Join(h.dir, "noise.key"),
		"derp.server.private_key_path": filepath.Join(h.dir, "derp.key"),
		"tailsql.state_dir":            filepath.Join(h.dir, "tailsql"),
		"unix_socket":                  filepath.Join(h.dir, "hs.sock"),
		"database.sqlite.path":         filepath.Join(h.dir, "hs.db"),
		"listen_addr":                  "127.0.0.1:0",
		"database.type":                "sqlite",
		"check_updates":                "false",
		"unix_socket_permission":       "0600",
		"policy.mode":                  "file",
		"oidc.issuer":                  `""`,
		"tls.acme.hostname":            `""`,
		"tls.acme.cache_dir":           filepath.Join(h.dir, "cache"),
		"tls.cert_path":                `""`,
		"tls.key_path":                 `""`,
		"cli.api_key":                  `""`,
	}
}
