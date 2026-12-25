package auth

import (
	"errors"
	"time"

	"github.com/alexedwards/scs/v2"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"gorm.io/gorm"
)

var (
	ErrLastAdmin   = errors.New("cannot remove the last admin")
	ErrNoUser      = errors.New("user not found")
	errUnknownRole = errors.New("unknown role")
)

type Store struct {
	*scs.SessionManager
	db *gorm.DB
}

type Account struct {
	ID       string
	LastSeen time.Time
	Hash     string
	Role     Role
}

type User struct {
	Account
	api.User
}

type ctxKey struct{}

type Role string

const (
	None    Role = "none"
	Viewer  Role = "viewer"
	Member  Role = "member"
	Manager Role = "manager"
	Admin   Role = "admin"
)

var ranks = map[Role]int{Viewer: 1, Member: 2, Manager: 3, Admin: 4}
