package backend

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"github.com/alexedwards/scs/gormstore"
	"github.com/alexedwards/scs/v2"
	"github.com/glebarez/sqlite"
	"github.com/juanfont/headscale/client"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/db/sqliteconfig"
	"github.com/juanfont/headscale/hscontrol/types"
	"gorm.io/gorm"
)

func New(dataDir string) (*Backend, error) {
	dataDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}

	defaults := map[string]string{
		"config.hujson": `{"server_url": "http://127.0.0.1"}`,
		"policy.hujson": "{}",
	}

	for name, data := range defaults {
		path := filepath.Join(dataDir, name)
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				return nil, err
			}
		}
	}

	dsn, err := sqliteconfig.Default(filepath.Join(dataDir, "aio.db")).ToURL()
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(dsn))
	if err != nil {
		return nil, err
	}

	return &Backend{dir: dataDir, db: db}, db.AutoMigrate(&User{})
}

func (b *Backend) Start(ctx context.Context) error {
	data, err := b.ReadConfig()
	if err != nil {
		return err
	}

	if b.config, err = b.loadConfig(data); err != nil {
		return err
	}

	if b.hs, err = hscontrol.NewHeadscale(ctx, b.config); err != nil {
		return err
	}

	if b.v0, err = client.New(client.Options{Socket: b.config.UnixSocket}); err != nil {
		return err
	}

	httpClient := &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", b.config.UnixSocket)
		},
	}}

	b.v2, err = apiv2.NewClientWithResponses("http://headscale", apiv2.WithHTTPClient(httpClient))
	return err
}

func (b *Backend) Sessions(ctx context.Context) (scs.Store, error) {
	store, err := gormstore.New(b.db)
	if err != nil {
		return nil, err
	}

	context.AfterFunc(ctx, store.StopCleanup)
	return store, nil
}

func (b *Backend) Serve(ctx context.Context) error {
	return b.hs.Serve(ctx)
}

func (b *Backend) HTTPHandler() http.Handler {
	return b.hs.HTTPHandler()
}

func (b *Backend) Config() types.Config {
	return *b.config
}
