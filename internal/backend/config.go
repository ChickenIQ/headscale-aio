package backend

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

func (b *Backend) FetchConfig() (string, error) {
	data, err := os.ReadFile(b.ConfigPath)
	return string(data), err
}

func (b *Backend) SaveConfig(data string) error {
	data = format(data)
	if err := b.checkConfig([]byte(data)); err != nil {
		return err
	}

	return atomicfile.WriteFile(b.ConfigPath, []byte(data), 0o600)
}

func (b *Backend) CheckConfig() error {
	data, err := b.FetchConfig()
	if err != nil {
		return err
	}

	return b.checkConfig([]byte(data))
}

func (b *Backend) checkConfig(data []byte) error {
	name := filepath.Base(b.ConfigPath)
	loaded, err := config.CheckConfigData(name, filepath.Ext(name), data, os.Environ())
	if err != nil {
		return err
	}

	loaded.Config.ConfigDir = filepath.Dir(b.ConfigPath)
	overrideConfig(loaded.Config)

	var report strings.Builder
	if err := config.CheckAll(&report, loaded.Config, loaded.Source(), nil); err != nil {
		return fmt.Errorf("%w\n%s", err, report.String())
	}

	return nil
}

func (b *Backend) SetServerURL(u string) error {
	data, err := b.FetchConfig()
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

	return b.SaveConfig(string(v.Pack()))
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
