package ui

import (
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/dustin/go-humanize"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/oapi-codegen/nullable"
)

var secretModal = templ.Attributes{"hx-target": "body", "hx-swap": "beforeend ignoreTitle:true", "hx-select": "#secret"}

func toast(msg string) templ.Attributes {
	return templ.Attributes{"data-toast": msg}
}

func status(n api.Node) string {
	if n.Expired {
		return "expired"
	}

	if !n.Approved {
		return "pending"
	}

	if n.ConnectedToControl {
		return "online"
	}

	return "offline"
}

func capitalize(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

func expires(k api.AuthKey) string {
	if k.State != api.AuthKeyStateValid {
		return capitalize(string(k.State))
	}

	return ago(k.Expiry)
}

func ago(t nullable.Nullable[time.Time]) string {
	v, err := t.Get()
	if err != nil {
		return "Never"
	}

	if time.Until(v) > 50*365*24*time.Hour {
		return "Never"
	}

	return capitalize(humanize.Time(v))
}
