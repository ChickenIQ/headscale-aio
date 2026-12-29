package store

import (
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

func (s *Store) LoadConfig() (*types.Config, error) {
	data, err := s.ReadConfig()
	if err != nil {
		return nil, err
	}

	return s.parseConfig(data)
}

func (s *Store) ReadConfig() (string, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, "config.hujson"))
	return string(data), err
}

func (s *Store) WriteConfig(data string) error {
	if _, err := s.parseConfig(data); err != nil {
		return err
	}

	return atomicfile.WriteFile(filepath.Join(s.dir, "config.hujson"), []byte(Format(data)), 0o600)
}

func (s *Store) parseConfig(data string) (*types.Config, error) {
	managed := s.managed()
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

	c.Config.ConfigDir = s.dir
	return c.Config, nil
}

func (s *Store) managed() map[string]string {
	return map[string]string{
		"policy.path":                  filepath.Join(s.dir, "policy.hujson"),
		"noise.private_key_path":       filepath.Join(s.dir, "noise.key"),
		"derp.server.private_key_path": filepath.Join(s.dir, "derp.key"),
		"tailsql.state_dir":            filepath.Join(s.dir, "tailsql"),
		"unix_socket":                  filepath.Join(s.dir, "hs.sock"),
		"database.sqlite.path":         filepath.Join(s.dir, "hs.db"),
		"tls.acme.cache_dir":           filepath.Join(s.dir, "cache"),
		"listen_addr":                  "127.0.0.1:0",
		"database.type":                "sqlite",
		"check_updates":                "false",
		"unix_socket_permission":       "0600",
		"policy.mode":                  "file",
		"oidc.issuer":                  `""`,
		"tls.acme.hostname":            `""`,
		"tls.cert_path":                `""`,
		"tls.key_path":                 `""`,
		"cli.api_key":                  `""`,
		"derp.paths":                   "[]",
		"dns.extra_records_path":       `""`,
	}
}
