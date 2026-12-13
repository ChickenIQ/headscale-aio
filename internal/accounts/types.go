package accounts

import (
	"errors"

	"github.com/chickeniq/headscale-aio/internal/hs"
	"gorm.io/gorm"
)

var (
	errNotEmail    = errors.New("the name must be an email, like person@example.com")
	errLastAdmin   = errors.New("cannot remove the last admin")
	errUnknownRole = errors.New("unknown role")
)

type Account struct {
	UserID string `gorm:"primaryKey"`
	Name   string
	Hash   string
	Role   Role
}

type Store struct {
	db *gorm.DB
	hs *hs.Headscale
}

type Role string

const (
	None   Role = "none"
	Viewer Role = "viewer"
	Member Role = "member"
	Admin  Role = "admin"
)
