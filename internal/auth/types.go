package auth

import (
	"errors"
	"time"

	"github.com/alexedwards/scs/v2"
	"gorm.io/gorm"
)

var (
	ErrFixedRole   = errors.New("service accounts keep their role")
	ErrLastAdmin   = errors.New("cannot remove the last admin")
	ErrNoUser      = errors.New("user not found")
	errUnknownRole = errors.New("unknown role")
)

type Store struct {
	*scs.SessionManager
	db *gorm.DB
}

type User struct {
	Id       string `gorm:"primaryKey"`
	Hash     string
	Role     Role
	LastSeen time.Time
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
	ApproveSSH
	RemediatePending
	permissionCount
)

type Scope int

const (
	Own Scope = 1 << iota
	LowerRoles
	SameRole
	Everyone
)

var grants = map[Role]map[Permission]Scope{
	Service: {},
	Admin:   everything(),
	Viewer:  {LogIn: Own, ApproveSSH: Own, View: Everyone, ViewKeys: Own, ViewUsers: Own},
	Member:  {RegisterDevices: Own, CreateKeys: Own, ManageNodes: Own, RevokeKeys: Own, ManageTags: Own},
	Manager: {UseSSH: Everyone, ApproveDevices: Own | LowerRoles | SameRole, ManageUsers: LowerRoles, ViewUsers: LowerRoles},
}
