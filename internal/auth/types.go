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
	ErrFixedRole   = errors.New("service accounts keep their role")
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
	Viewer  Role = "viewer"
	Member  Role = "member"
	Manager Role = "manager"
	Admin   Role = "admin"
	Service Role = "service"
)

var ranks = map[Role]int{Viewer: 1, Member: 2, Manager: 3, Admin: 4}

type Permission int

const (
	LogIn Permission = iota
	View
	ViewKeys
	ViewUsers
	UseSSH
	RegisterDevices
	CreateKeys
	ManageNodes
	RevokeKeys
	ApproveDevices
	ManageUsers
	ManageTags
	ManageRoutes
	ManageExpiry
	ManageAPIKeys
	EditSettings
	HoldAPIKeys
	ApproveSSH
)

type Scope int

const (
	Own Scope = 1 << iota
	LowerRoles
	SameRole
	Everyone
)

var grants = map[Role]map[Permission]Scope{
	Viewer:  {LogIn: Own, ApproveSSH: Own, View: Everyone, ViewKeys: Own, ViewUsers: Own},
	Member:  {RegisterDevices: Own, CreateKeys: Own, ManageNodes: Own, RevokeKeys: Own},
	Manager: {UseSSH: Everyone, ApproveDevices: Own | LowerRoles | SameRole, ManageUsers: LowerRoles, ViewUsers: LowerRoles},
	Admin: {
		LogIn: Everyone, View: Everyone, ViewKeys: Everyone, ViewUsers: Everyone, UseSSH: Everyone, RegisterDevices: Everyone, CreateKeys: Everyone,
		ManageNodes: Everyone, RevokeKeys: Everyone, ApproveDevices: Everyone, ManageUsers: Everyone, ManageTags: Everyone,
		ManageRoutes: Everyone, ManageExpiry: Everyone, ManageAPIKeys: Everyone, EditSettings: Everyone,
	},
	Service: {HoldAPIKeys: Own},
}
