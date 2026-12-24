package store

import (
	"errors"
	"time"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"gorm.io/gorm"
)

var (
	ErrNotEmail    = errors.New("the name must be an email of letters, digits, '.', '-' and '_', like person@example.com")
	ErrNameTaken   = errors.New("a user with this email already exists")
	ErrLastAdmin   = errors.New("cannot remove the last admin")
	errUnknownRole = errors.New("unknown role")
)

type Store struct {
	db *gorm.DB
	hs *backend.Backend
}

type Account struct {
	UserID   string `gorm:"primaryKey"`
	LastSeen time.Time
	Name     string
	Hash     string
	Role     Role
}

type Role string

const (
	None    Role = "none"
	Viewer  Role = "viewer"
	Member  Role = "member"
	Manager Role = "manager"
	Admin   Role = "admin"
)
