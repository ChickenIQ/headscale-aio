package store

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/hs"
	"gorm.io/gorm"
)

var (
	errNotEmail    = errors.New("the name must be an email, like person@example.com")
	errNameTaken   = errors.New("a user with this email already exists")
	errLastAdmin   = errors.New("cannot remove the last admin")
	errUnknownRole = errors.New("unknown role")
)

type Store struct {
	db *gorm.DB
	hs *hs.Headscale
}
