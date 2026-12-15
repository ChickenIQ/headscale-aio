package ui

import (
	"cmp"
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

	if !n.Approved {
		return "pending"
	}

	if n.ConnectedToControl {
		return "online"
	}

	return "offline"
}

func expires(k api.AuthKey) string {
	if k.State != api.AuthKeyStateValid {
		return strings.ToUpper(string(k.State[:1])) + string(k.State[1:])
	}

	return ago(k.Expiry)
}

func ago(t nullable.Nullable[time.Time]) string {
	v, err := t.Get()
	if err != nil {
		return "never"
	}

	if time.Until(v) > 50*365*24*time.Hour {
		return "never"
	}

	return humanize.Time(v)
}
