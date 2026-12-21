package ui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/dustin/go-humanize"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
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
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}

func expires(state string, expiry time.Time) string {
	if state != "valid" {
		return capitalize(state)
	}

	return since(expiry)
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

var problems = map[string][2]string{
	"node_name_invalid":   {"Invalid Name", "The name isn’t a valid DNS name, so the node can’t connect. Rename it."},
	"node_expiry_invalid": {"Invalid Key Expiry", "The stored key expiry is out of range, so the node can’t connect. Turn key expiry off or expire the node."},
}

func problem(code string) [2]string {
	if p, ok := problems[code]; ok {
		return p
	}

	return [2]string{"Problem", "headscale reports " + code + " for this node."}
}

type choice struct{ Value, Label string }

func tagChoices(tags []api.Tag, current []string) []choice {
	var choices []choice
	for _, t := range tags {
		if t.InPolicy || slices.Contains(current, t.Tag) {
			choices = append(choices, choice{t.Tag, t.Tag})
		}
	}

	return choices
}

func userChoices(users []accounts.Account) []choice {
	choices := make([]choice, len(users))
	for i, u := range users {
		choices[i] = choice{u.UserID, u.Name}
	}

	return choices
}

func distro(n *api.Node, d *apiv2.Device) string {
	if d.Distro == nil || d.Distro.Name == "" {
		return n.Os
	}

	return d.Distro.Name + " " + d.Distro.Version
}

func connectivity(d *apiv2.Device) string {
	c, s := d.ClientConnectivity, d.ClientConnectivity.ClientSupports
	features := []struct {
		name string
		ok   bool
	}{{"Shields Up", d.BlocksIncomingConnections}, {"UDP", s.Udp}, {"IPv6", s.Ipv6}, {"UPnP", s.Upnp}, {"NAT-PMP", s.Pmp}, {"PCP", s.Pcp}, {"Hard NAT", c.MappingVariesByDestIP}}

	var parts []string
	for _, f := range features {
		if f.ok {
			parts = append(parts, f.name)
		}
	}

	return cmp.Or(strings.Join(parts, ", "), "Relay only")
}

func joined(n *api.Node) string {
	method := map[api.NodeRegisterMethod]string{
		api.NodeRegisterMethodAuthKey: "Auth key",
		api.NodeRegisterMethodCli:     "Login link",
		api.NodeRegisterMethodOidc:    "OIDC",
	}[n.RegisterMethod]

	by, err := n.CreatedBy.Get()
	if method == "" || err != nil || by.LoginName == "" {
		return method
	}

	return method + " - " + by.LoginName
}
