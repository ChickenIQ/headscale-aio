package hs

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	data = format(data)
	if err := h.checkConfig([]byte(data)); err != nil {
		return err
	}

	return atomicfile.WriteFile(h.ConfigPath, []byte(data), 0o600)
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
		return err
	}

	loaded.Config.ConfigDir = filepath.Dir(h.ConfigPath)
	overrideConfig(loaded.Config)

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

func overrideConfig(c *types.Config) {
	if c.ServerURL == "" {
		c.ServerURL = "http://127.0.0.1"
	}

	c.Policy.Mode = types.PolicyModeDB
	c.Addr = "127.0.0.1:0"
}

func format(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
}
