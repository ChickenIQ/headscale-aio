package hs

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/tailscale/hujson"
)

func (h *Headscale) FetchConfig() (string, error) {
	data, err := os.ReadFile(h.ConfigPath)
	return string(data), err
}

func (h *Headscale) SaveConfig(data string) error {
	tmp, err := os.CreateTemp(filepath.Dir(h.ConfigPath), ".headscale-aio-*"+filepath.Ext(h.ConfigPath))
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	_, err = tmp.WriteString(format(data))
	if err := errors.Join(err, tmp.Chmod(0o600), tmp.Close()); err != nil {
		return err
	}

	loaded, err := config.CheckConfig(tmp.Name(), os.Environ())

	var report strings.Builder
	if err := config.CheckAll(&report, loaded.Config, loaded.Source(), err); err != nil {
		return fmt.Errorf("%w\n%s", err, report.String())
	}

	return os.Rename(tmp.Name(), h.ConfigPath)
}

func (h *Headscale) SetServerURL(u string) error {
	data, err := h.FetchConfig()
	if err != nil {
		return err
	}

	v, err := hujson.Parse([]byte(data))
	if err != nil {
		return err
	}

	patch, _ := json.Marshal([]map[string]string{{"op": "add", "path": "/server_url", "value": u}})
	if err := v.Patch(patch); err != nil {
		return err
	}

	return h.SaveConfig(string(v.Pack()))
}

func format(data string) string {
	b, err := hujson.Format([]byte(data))
	if err != nil {
		return data
	}

	return string(b)
}
