package auth

import (
	"errors"
	"time"

	"github.com/alexedwards/scs/v2"
	"gorm.io/gorm"
)

var (
	ErrLastAdmin   = errors.New("cannot remove the last admin")
	ErrToken       = errors.New("invalid token")
	ErrUnknownRole = errors.New("unknown role")
	ErrDenied      = errors.New("not allowed")
	ErrNotFound    = errors.New("not found")
)

type Auth struct {
	*scs.SessionManager
	db *gorm.DB
}

type Account struct {
	LastSeen time.Time
	Hash     string
	Role     Role
	Id       string `gorm:"primaryKey"`
}

type ctxKey struct{}

type Role string

const (
	Viewer Role = "viewer"
	Member Role = "member"
	Admin  Role = "admin"
)

var ranks = map[Role]int{Viewer: 1, Member: 2, Admin: 3}
