package ui

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/oapi-codegen/nullable"
)

type MessageType int

const (
	MessageInfo MessageType = iota
	MessageError
	MessageSecret
)

type Message struct {
	Text string
	Type MessageType
}

type messagesKey struct{}

func WithMessages(ctx context.Context, m ...Message) context.Context {
	return context.WithValue(ctx, messagesKey{}, slices.Concat(messages(ctx), m))
}

func messages(ctx context.Context) []Message {
	m, _ := ctx.Value(messagesKey{}).([]Message)
	return m
}

func owner(o api.UserOrTags) string {
	v := o.GetOrEmpty()
	if u, err := v.User.Get(); err == nil {
		return cmp.Or(u.Name, u.LoginName)
	}

	return strings.Join(v.Tags, ", ")
}

func status(n api.Node) string {
	if n.Expired {
		return "expired"
	}

	if n.ConnectedToControl {
		return "online"
	}

	return "offline"
}

func ago(t nullable.Nullable[time.Time]) string {
	v, err := t.Get()
	if err != nil {
		return "never"
	}

	return humanize.Time(v)
}
