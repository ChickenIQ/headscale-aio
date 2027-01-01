package auth

import (
	"context"
	"time"

	"github.com/alexedwards/scs/gormstore"
	"github.com/alexedwards/scs/v2"
	"github.com/chickeniq/headscale-aio/internal/store"
)

func New(st *store.Store) (*Auth, error) {
	db := st.DB()
	if err := db.AutoMigrate(&Account{}); err != nil {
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

	return &Auth{db: db, SessionManager: sm}, nil
}

func (s *Auth) Login(ctx context.Context, token string) error {
	a, err := s.AccountFromToken(token)
	if err != nil {
		return err
	}

	if !a.AtLeast(Viewer) {
		return ErrDenied
	}

	if err := s.RenewToken(ctx); err != nil {
		return err
	}

	s.Put(ctx, "hash", a.Hash)
	return nil
}

func (s *Auth) FromSession(ctx context.Context) (Account, error) {
	return s.fromHash(s.GetString(ctx, "hash"))
}

func WithAccount(ctx context.Context, a Account) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

func CurrentAccount(ctx context.Context) Account {
	a, _ := ctx.Value(ctxKey{}).(Account)
	return a
}
