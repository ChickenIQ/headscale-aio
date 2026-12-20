package ui

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/dustin/go-humanize"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/oapi-codegen/nullable"
)

var secretModal = templ.Attributes{"hx-target": "body", "hx-swap": "beforeend ignoreTitle:true", "hx-select": "#secret"}

var docs = map[string]string{
	"Config": "https://headscale.net/stable/ref/configuration/",
	"Policy": "https://headscale.net/stable/ref/acls/",
}

func toast(msg string) templ.Attributes {
	return templ.Attributes{"data-toast": msg}
}

func joinText(deviceApproval bool) string {
	if deviceApproval {
		return "It will join your tailnet once an admin approves it."
	}

	return "It will join your tailnet."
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

	return since(get(k.Expiry))
}

func get(t nullable.Nullable[time.Time]) time.Time {
	v, _ := t.Get()
	return v
}

func stamp(t time.Time) string {
	return strconv.FormatInt(max(t.Unix(), 0), 10)
}

func since(t time.Time) string {
	if t.IsZero() || time.Until(t) > 50*365*24*time.Hour {
		return "Never"
	}

	return capitalize(humanize.Time(t))
}

func hasExit(routes []string) bool {
	return slices.Contains(routes, hs.ExitRoutes[0])
}

func routesVariant(routes, enabled []string) string {
	if slices.ContainsFunc(routes, func(r string) bool { return !slices.Contains(enabled, r) }) {
		return "warning"
	}

	return "outline"
}

func subnets(routes []string) []string {
	return slices.DeleteFunc(slices.Clone(routes), func(r string) bool { return slices.Contains(hs.ExitRoutes, r) })
}

func tagChoices(tags []api.Tag, current []string) []string {
	var choices []string
	for _, t := range tags {
		if t.InPolicy || slices.Contains(current, t.Tag) {
			choices = append(choices, t.Tag)
		}
	}

	return choices
}
