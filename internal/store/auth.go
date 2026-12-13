package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"github.com/chickeniq/headscale-aio/internal/accounts"
)

func (s *Store) Login(token string) (accounts.Account, bool) {
	return s.FromHash(hash(token))
}

func (s *Store) FromHash(hash string) (accounts.Account, bool) {
	return find(s.db, "hash = ?", hash)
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
