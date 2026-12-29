package auth

import (
	"context"
	"time"

	"github.com/alexedwards/scs/gormstore"
	"github.com/alexedwards/scs/v2"
	"github.com/chickeniq/headscale-aio/internal/store"
)

func New(st *store.Store) (*Store, error) {
	db := st.DB()
	if err := db.AutoMigrate(&User{}); err != nil {
		return nil, err
	}

	sessions, err := gormstore.New(db)
	if err != nil {
		return nil, err
	}

	sm := scs.New()
	sm.Lifetime = 30 * 24 * time.Hour
	sm.HashTokenInStore = true
	sm.Cookie.Secure = true
	sm.Cookie.Path = "/aio"
	sm.Store = sessions

	return &Store{SessionManager: sm, db: db}, nil
}

func (s *Store) FromSession(ctx context.Context) (User, error) {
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
