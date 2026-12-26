package backend

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/juanfont/headscale/hscontrol/config"
	"github.com/juanfont/headscale/hscontrol/types"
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
	c, err := config.CheckConfigData("config.hujson", ".hujson", []byte(data), append(os.Environ(),
		"HEADSCALE_DERP_SERVER_PRIVATE_KEY_PATH="+filepath.Join(b.dir, "derp.key"),
		"HEADSCALE_NOISE_PRIVATE_KEY_PATH="+filepath.Join(b.dir, "noise.key"),
		"HEADSCALE_DATABASE_SQLITE_PATH="+filepath.Join(b.dir, "hs.db"),
		"HEADSCALE_TAILSQL_STATE_DIR="+filepath.Join(b.dir, "tailsql"),
		"HEADSCALE_POLICY_PATH="+filepath.Join(b.dir, "policy.hujson"),
		"HEADSCALE_TLS_ACME_CACHE_DIR="+filepath.Join(b.dir, "cache"),
		"HEADSCALE_UNIX_SOCKET="+filepath.Join(b.dir, "hs.sock"),
		"HEADSCALE_UNIX_SOCKET_PERMISSION=0600",
		"HEADSCALE_LISTEN_ADDR=127.0.0.1:0",
		"HEADSCALE_DATABASE_TYPE=sqlite",
		"HEADSCALE_CHECK_UPDATES=false",
		"HEADSCALE_POLICY_MODE=file",
		`HEADSCALE_OIDC_ISSUER=""`,
	))
	if err != nil {
		return nil, err
	}

	c.Config.ConfigDir = b.dir
	return c.Config, nil
}
