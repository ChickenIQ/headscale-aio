package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

func (s *Store) Login(token string) (Account, bool) {
	return s.FromHash(hash(token))
}

func (s *Store) FromHash(hash string) (Account, bool) {
	return find(s.db, "hash = ?", hash)
}

func (s *Store) UpdateLastSeen(a Account) error {
	if a.UserID == "" || time.Since(a.LastSeen) < time.Minute {
		return nil
	}

	return update(s.db, a.UserID, "last_seen", time.Now())
}

func (s *Store) NewToken(userID string) (string, string, error) {
	token := newToken()
	h := hash(token)
	return token, h, update(s.db, userID, "hash", h)
}

func newToken() string {
	return "hsaio_" + rand.Text() + rand.Text()
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type ctxKey struct{}

func WithAccount(ctx context.Context, a Account) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

func FromContext(ctx context.Context) Account {
	a, _ := ctx.Value(ctxKey{}).(Account)
	return a
}
