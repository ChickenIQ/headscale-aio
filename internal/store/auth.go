package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/chickeniq/headscale-aio/internal/accounts"
)

func (s *Store) Login(token string) (accounts.Account, bool) {
	return s.FromHash(hash(token))
}

func (s *Store) FromHash(hash string) (accounts.Account, bool) {
	return find(s.db, "hash = ?", hash)
}

func (s *Store) UpdateLastSeen(a accounts.Account) error {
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
	return rand.Text() + rand.Text()
}

func hash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
