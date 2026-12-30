package ui

import (
	"cmp"
	"context"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/dustin/go-humanize"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/oapi-codegen/nullable"
	g "maragu.dev/gomponents"
)

type Page func(ctx context.Context) g.Node

type configKey struct{}

func WithConfig(ctx context.Context, c types.Config) context.Context {
	return context.WithValue(ctx, configKey{}, c)
}

func config(ctx context.Context) types.Config {
	c, _ := ctx.Value(configKey{}).(types.Config)
	return c
}

var docs = map[string]struct{ label, url string }{
	"Error":  {"AIO", "https://github.com/ChickenIQ/headscale-aio/wiki"},
	"Config": {"Config", "https://headscale.net/stable/ref/configuration/"},
	"Policy": {"Policy", "https://headscale.net/stable/ref/acls/"},
}

var errorColors = []struct {
	pattern *regexp.Regexp
	color   string
}{
	{regexp.MustCompile(`&#34;.*?&#34;`), "text-success"},
	{regexp.MustCompile(`Fatal config error`), "text-destructive"},
	{regexp.MustCompile(`(?m)^ +\w+:`), "text-info"},
	{regexp.MustCompile(`line \d+, column \d+|\w+\.hujson:\d+:\d+`), "text-warning"},
}

func highlightError(s string) g.Node {
	s = html.EscapeString(s)
	for _, c := range errorColors {
		s = c.pattern.ReplaceAllString(s, `<span class="`+c.color+`">$0</span>`)
	}

	return g.Raw(s)
}

func joinText(approval bool) string {
	if approval {
		return "It will join your tailnet once an admin approves it."
	}

	return "It will join your tailnet."
}

func status(n v0.Node) string {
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

func expiryDate(t time.Time) string {
	if since(t) == "Never" {
		return ""
	}

	verb := "Expires "
	if t.Before(time.Now()) {
		verb = "Expired "
	}

	return verb + t.Format("Jan 2, 2006 15:04 MST")
}

func since(t time.Time) string {
	if t.IsZero() || time.Until(t) > 50*365*24*time.Hour {
		return "Never"
	}

	return capitalize(humanize.Time(t))
}

func hasExit(routes []string) bool {
	return slices.Contains(routes, "0.0.0.0/0")
}

func routesVariant(routes, enabled []string) string {
	if slices.ContainsFunc(routes, func(r string) bool { return !slices.Contains(enabled, r) }) {
		return "warning"
	}

	return "outline"
}

func subnets(routes []string) []string {
	return slices.DeleteFunc(slices.Clone(routes), func(r string) bool { return r == "0.0.0.0/0" || r == "::/0" })
}

var problems = map[string][2]string{
	"node_name_invalid":   {"Invalid Name", "The name isn’t a valid DNS name, so the node can’t connect. Rename it."},
	"node_expiry_invalid": {"Invalid Key Expiry", "The stored key expiry is out of range, so the node can’t connect. Turn key expiry off or expire the node."},
}

func problem(code string) [2]string {
	if p, ok := problems[code]; ok {
		return p
	}

	return [2]string{"Unknown Error", "headscale reports " + code + " for this node."}
}

type choice struct{ Value, Label string }

type action struct{ label, variant, method, url, toast string }

type PendingItems struct {
	Users       []v0.User
	Unsupported []v0.User
	Orphans     []auth.Account
	JoinKeys    []v0.AuthKey
	APIKeys     []v0.APIKey
	Accounts    map[string]auth.Account
}

var joinFlags = []choice{
	{"--ssh", "Tailscale SSH"},
	{"--advertise-exit-node", "Exit Node"},
	{"--accept-routes", "Accept Routes"},
	{"--accept-dns", "Accept DNS"},
	{"--force-reauth", "Force Reauth"},
	{"--reset", "Reset"},
}

func tagChoices(tags []v0.Tag, current []string) []choice {
	var choices []choice
	for _, t := range tags {
		if t.InPolicy || slices.Contains(current, t.Tag) {
			choices = append(choices, choice{t.Tag, t.Tag})
		}
	}

	return choices
}

type filter struct {
	Name, Label string
	Choices     []choice
	Search      bool
}

func choices(values ...string) []choice {
	c := make([]choice, len(values))
	for i, v := range values {
		c[i] = choice{v, capitalize(v)}
	}

	return c
}

func ownerFilter[T any](items []T, owner func(T) v0.UserOrTags) filter {
	var owners, tags []choice
	seen := map[string]bool{}
	for _, it := range items {
		o := owner(it).GetOrEmpty()
		for _, t := range o.Tags {
			if !seen[t] {
				seen[t] = true
				tags = append(tags, choice{t, t})
			}
		}

		u, err := o.User.Get()
		if err != nil || seen[u.Id] {
			continue
		}

		seen[u.Id] = true
		owners = append(owners, choice{u.Id, cmp.Or(u.Name, u.LoginName)})
	}

	byLabel := func(a, b choice) int { return strings.Compare(a.Label, b.Label) }
	slices.SortFunc(owners, byLabel)
	slices.SortFunc(tags, byLabel)

	return filter{"owner", "Owner", append(owners, tags...), true}
}

func ownerKey(o v0.UserOrTags) string {
	v := o.GetOrEmpty()
	u, err := v.User.Get()
	if err != nil {
		return strings.Join(v.Tags, " ")
	}

	return u.Id
}

func ownerSort(o v0.UserOrTags) string {
	v := o.GetOrEmpty()
	if u, err := v.User.Get(); err == nil {
		return "0 " + cmp.Or(u.Name, u.LoginName)
	}

	return "1 " + strconv.Itoa(len(v.Tags)) + " " + strings.Join(v.Tags, " ")
}

func routeKinds(routes []string) string {
	var kinds []string
	if hasExit(routes) {
		kinds = append(kinds, "exit")
	}

	if len(subnets(routes)) > 0 {
		kinds = append(kinds, "subnets")
	}

	return strings.Join(kinds, " ")
}

func usage(k v0.AuthKey) string {
	if k.Reusable {
		return "Reusable"
	}

	return "Single Use"
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}

	return strconv.Itoa(n) + " " + noun + "s"
}

func selfFirst(users []backend.User, id string) []backend.User {
	i := slices.IndexFunc(users, func(u backend.User) bool { return u.Id == id })
	if i <= 0 {
		return users
	}

	return slices.Concat(users[i:i+1], users[:i], users[i+1:])
}

func userChoices(a auth.Account, users []backend.User) []choice {
	var choices []choice
	for _, u := range users {
		if a.CanAccess(u.Id) {
			choices = append(choices, choice{u.Id, u.Name})
		}
	}

	return choices
}

func distro(n *v0.Node, d *v2.Device) string {
	if d.Distro == nil || d.Distro.Name == "" {
		return n.Os
	}

	return d.Distro.Name + " " + d.Distro.Version
}

func connectivity(d *v2.Device) string {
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

func joined(n *v0.Node) string {
	method := map[v0.NodeRegisterMethod]string{
		v0.NodeRegisterMethodAuthKey: "Auth key",
		v0.NodeRegisterMethodCli:     "Login link",
		v0.NodeRegisterMethodOidc:    "OIDC",
	}[n.RegisterMethod]

	by, err := n.CreatedBy.Get()
	if method == "" || err != nil || by.LoginName == "" {
		return method
	}

	return method + " (" + by.LoginName + ")"
}

func unsupportedFields(u v0.User) string {
	var fields []string
	for _, f := range []struct{ value, name string }{{u.Email, "email"}, {u.DisplayName, "display name"}, {u.ProfilePicUrl, "profile picture"}} {
		if f.value != "" {
			fields = append(fields, f.name)
		}
	}

	var text []string
	if len(fields) > 0 {
		text = append(text, "Unused fields: "+strings.Join(fields, ", ")+".")
	}

	if u.Provider != v0.UserProviderLocal {
		text = append(text, strings.ToUpper(string(u.Provider))+" user.")
	}

	return strings.Join(text, " ")
}
