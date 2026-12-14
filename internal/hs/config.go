package hs

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/tailscale/hujson"
	"tailscale.com/atomicfile"
)

func (h *Headscale) FetchConfig() (string, error) {
	data, err := os.ReadFile(h.ConfigPath)
	return string(data), err
}

func (h *Headscale) SaveConfig(data string) error {
	b := []byte(format(data))
	if err := h.checkConfig(b); err != nil {
		return err
	}

	return atomicfile.WriteFile(h.ConfigPath, b, 0o600)
}

func (h *Headscale) CheckConfig() error {
	data, err := h.FetchConfig()
	if err != nil {
		return err
	}

	return h.checkConfig([]byte(data))
}

func (h *Headscale) checkConfig(b []byte) error {
	name := filepath.Base(h.ConfigPath)
	loaded, err := config.CheckConfigData(name, filepath.Ext(name), b, os.Environ())
	if err != nil {
		return configError(err)
	}

	loaded.Config.ConfigDir = filepath.Dir(h.ConfigPath)

	var report strings.Builder
	if err := config.CheckAll(&report, loaded.Config, loaded.Source(), nil); err != nil {
		return fmt.Errorf("%w\n%s", err, report.String())
	}

	return nil
}

func (h *Headscale) SetServerURL(u string) error {
	data, err := h.FetchConfig()
	if err != nil {
		return err
	}

	v, err := hujson.Parse([]byte(cmp.Or(strings.TrimSpace(data), "{}")))
	if err != nil {
		return err
	}

	patch, _ := json.Marshal([]map[string]string{{"op": "add", "path": "/server_url", "value": u}})
	if err := v.Patch(patch); err != nil {
		return err
	}

	return h.SaveConfig(string(v.Pack()))
}

func configError(err error) error {
	var ce *types.ConfigError
	if !errors.As(err, &ce) {
		return err
	}

	lines := []string{ce.Reason, ce.Detail, ce.Hint}
	return errors.New(strings.Join(slices.DeleteFunc(lines, func(s string) bool { return s == "" }), "\n"))
}

func format(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
}
