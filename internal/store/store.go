package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"github.com/juanfont/headscale/hscontrol/db/sqliteconfig"
	"gorm.io/gorm"
)

func New(dataDir string) (*Store, error) {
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

	for name, content := range defaults {
		path := filepath.Join(dataDir, name)
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		if len(bytes.TrimSpace(data)) > 0 {
			continue
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			return nil, err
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

	return &Store{dir: dataDir, db: db}, nil
}

func (s *Store) DB() *gorm.DB {
	return s.db
}
