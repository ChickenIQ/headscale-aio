package auth

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/alexedwards/scs/gormstore"
	"github.com/alexedwards/scs/v2"
	"github.com/glebarez/sqlite"
	"github.com/juanfont/headscale/hscontrol/db/sqliteconfig"
	"gorm.io/gorm"
)

func New(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}

	dsn, err := sqliteconfig.Default(filepath.Join(dataDir, "aio.db")).ToURL()
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(dsn))
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&Account{}); err != nil {
		return nil, err
	}

	store, err := gormstore.New(db)
	if err != nil {
		return nil, err
	}

	sm := scs.New()
	sm.Lifetime = 30 * 24 * time.Hour
	sm.HashTokenInStore = true
	sm.Cookie.Secure = true
	sm.Cookie.Path = "/aio"
	sm.Store = store

	return &Store{SessionManager: sm, db: db}, nil
}

func (s *Store) FromSession(ctx context.Context) (Account, error) {
	return s.FromHash(s.GetString(ctx, "hash"))
}

func (s *Store) Renew(ctx context.Context, hash string) error {
	if err := s.RenewToken(ctx); err != nil {
		return err
	}

	s.Put(ctx, "hash", hash)
	return nil
}

func WithUser(ctx context.Context, u User) context.Context {
	return context.WithValue(ctx, ctxKey{}, u)
}

func CurrentUser(ctx context.Context) User {
	u, _ := ctx.Value(ctxKey{}).(User)
	return u
}
