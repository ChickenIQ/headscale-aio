package backend

import (
	"errors"
	"time"

	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol"
	"github.com/juanfont/headscale/hscontrol/types"

	"gorm.io/gorm"
)

var (
	ErrNotEmail    = errors.New("the name must be an email of letters, digits, '.', '-' and '_', like person@example.com")
	ErrNameTaken   = errors.New("a user with this email already exists")
	ErrLastAdmin   = errors.New("cannot remove the last admin")
	errUnknownRole = errors.New("unknown role")
)

type Backend struct {
	V2     *apiv2.ClientWithResponses
	Client *api.ClientWithResponses
	app    *hscontrol.Headscale
	db     *gorm.DB

	Config     *types.Config
	ConfigPath string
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
