package backend

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

func (b *Backend) Login(token string) (User, bool) {
	return b.FromHash(hash(token))
}

func (b *Backend) FromHash(hash string) (User, bool) {
	return find(b.db, "hash = ?", hash)
}

func (b *Backend) UpdateLastSeen(a User) error {
	if a.ID == "" || time.Since(a.LastSeen) < time.Minute {
		return nil
	}

	return update(b.db, a.ID, "last_seen", time.Now())
}

func (b *Backend) NewToken(userID string) (string, string, error) {
	token := newToken()
	h := hash(token)
	return token, h, update(b.db, userID, "hash", h)
}

func newToken() string {
	return "hsaio_" + rand.Text() + rand.Text()
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type ctxKey struct{}

func WithUser(ctx context.Context, a User) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

func FromContext(ctx context.Context) User {
	a, _ := ctx.Value(ctxKey{}).(User)
	return a
}
