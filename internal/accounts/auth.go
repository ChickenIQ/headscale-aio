package accounts

import (
	"context"
	"time"
)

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

type ctxKey struct{}

func WithAccount(ctx context.Context, a Account) context.Context {
	return context.WithValue(ctx, ctxKey{}, a)
}

func FromContext(ctx context.Context) Account {
	a, _ := ctx.Value(ctxKey{}).(Account)
	return a
}
