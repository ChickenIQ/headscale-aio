package ui

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

var updateRefusedReasons = map[string]string{
	"updatesNotAllowed": "The node doesn’t allow remote updates. Run tailscale set --auto-update on it.",
	"timeout":           "The node didn’t answer in time.",
	"clientRefused":     "The node refused the update.",
	"notConnected":      "The node is offline.",
}

func errorMessage(err error) string {
	re, ok := errors.AsType[*v0.ResponseError](err)
	if !ok || re.Problem == nil {
		return err.Error()
	}

	if re.Problem.Code == v0.ProblemCodeUpdateRefused {
		reason, _ := re.Problem.Details["reason"].(string)
		return cmp.Or(updateRefusedReasons[reason], re.Problem.Title)
	}

	var lines []string
	if re.Problem.Code != v0.ProblemCodeInvalidField || len(re.Problem.Errors) == 0 {
		lines = append(lines, cmp.Or(re.Problem.Detail, re.Problem.Title, err.Error()))
	}

	for _, e := range re.Problem.Errors {
		if e.Location != "" {
			e.Message = e.Location[strings.LastIndex(e.Location, ".")+1:] + " " + e.Message
		}

		lines = append(lines, e.Message)
	}

	var p struct{ Details v0.PolicyInvalidDetails }
	_ = json.Unmarshal(re.Body, &p)

	for _, e := range p.Details.PolicyErrors {
		if line, err := e.Line.Get(); err == nil {
			column, _ := e.Column.Get()
			e.Message = fmt.Sprintf("line %d:%d: %s", line, column, e.Message)
		}

		lines = append(lines, e.Message)
	}

	return strings.Join(lines, "\n")
}

func highlightError(s string) g.Node {
	s = html.EscapeString(s)
	for _, c := range errorColors {
		s = c.pattern.ReplaceAllString(s, `<span class="`+c.color+`">$0</span>`)
	}

	return g.Raw(s)
}

var nodeStatuses = []string{"pending", "online", "offline", "expired"}

func status(n backend.Node) string {
	switch {
	case n.Expired:
		return "expired"
	case !n.Approved:
		return "pending"
	case n.ConnectedToControl:
		return "online"
	default:
		return "offline"
	}
}

func capitalize(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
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

func needsBackfill(nodes []backend.Node, p types.PrefixesConfig) bool {
	return slices.ContainsFunc(nodes, func(n backend.Node) bool {
		addrs := strings.Join(n.Addresses, " ")
		return strings.Contains(addrs, ".") != (p.V4 != nil) || strings.Contains(addrs, ":") != (p.V6 != nil)
	})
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

type choice struct{ Value, Label string }

type action struct{ label, variant, method, url, toast string }

var joinFlags = []choice{
	{"--ssh", "Tailscale SSH"},
	{"--advertise-exit-node", "Exit Node"},
	{"--accept-routes", "Accept Routes"},
	{"--accept-dns", "Accept DNS"},
	{"--force-reauth", "Force Reauth"},
	{"--reset", "Reset"},
}

func tagChoices(tags []v0.Tag, current []string) []choice {
	names := slices.Clone(current)
	for _, t := range tags {
		if t.InPolicy {
			names = append(names, t.Tag)
		}
	}

	slices.Sort(names)

	var choices []choice
	for _, name := range slices.Compact(names) {
		choices = append(choices, choice{name, name})
	}

	return choices
}

type filter struct {
	Label   string
	Choices []choice
}

func choices(values ...string) []choice {
	c := make([]choice, len(values))
	for i, v := range values {
		c[i] = choice{v, capitalize(v)}
	}

	return c
}

func ownerFilter(owners []v0.UserOrTags) filter {
	var users, tags []choice
	for _, owner := range owners {
		o := owner.GetOrEmpty()
		if u, err := o.User.Get(); err == nil {
			users = append(users, choice{u.Id, cmp.Or(u.Name, u.LoginName)})
		}

		for _, t := range o.Tags {
			tags = append(tags, choice{t, t})
		}
	}

	unique := func(c []choice) []choice {
		slices.SortFunc(c, func(a, b choice) int {
			return cmp.Or(strings.Compare(a.Label, b.Label), strings.Compare(a.Value, b.Value))
		})

		return slices.Compact(c)
	}

	return filter{"Owner", append(unique(users), unique(tags)...)}
}

func canManage(a auth.Account, owner v0.UserOrTags) bool {
	return a.AtLeast(auth.Member) && a.CanAccess(owner.GetOrEmpty().User.GetOrEmpty().Id)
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

type option struct {
	name string
	on   bool
}

func enabled(options ...option) []string {
	var names []string
	for _, o := range options {
		if o.on {
			names = append(names, o.name)
		}
	}

	return names
}

func join(sep string, options ...option) string {
	return strings.Join(enabled(options...), sep)
}

func keyType(k v0.AuthKey) choice {
	if k.Reusable {
		return choice{"reusable", "Reusable"}
	}

	return choice{"single-use", "Single Use"}
}

func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}

	return strconv.Itoa(n) + " " + noun + "s"
}

func distro(n backend.Node) string {
	if n.Distro == nil || n.Distro.Name == "" {
		return n.Os
	}

	return n.Distro.Name + " " + n.Distro.Version
}

func connectivity(n backend.Node) string {
	s := n.Connectivity.ClientSupports
	return cmp.Or(join(", ",
		option{"Shields Up", n.ShieldsUp},
		option{"UDP", s.Udp},
		option{"IPv6", s.Ipv6},
		option{"UPnP", s.Upnp},
		option{"NAT-PMP", s.Pmp},
		option{"PCP", s.Pcp},
		option{"Hard NAT", n.Connectivity.MappingVariesByDestIP},
	), "Relay only")
}

func joined(n backend.Node) string {
	method := map[v0.NodeRegisterMethod]string{
		v0.NodeRegisterMethodAuthKey: "Auth key",
		v0.NodeRegisterMethodCli:     "Login link",
		v0.NodeRegisterMethodOidc:    "Login link",
	}[n.RegisterMethod]

	by, err := n.CreatedBy.Get()
	if method == "" || err != nil || by.LoginName == "" {
		return method
	}

	return method + " (" + by.LoginName + ")"
}

func userName(u backend.User) string {
	return cmp.Or(u.Name, u.LoginName, "User #"+u.Id)
}

func userProblems(u backend.User) string {
	fields := profileFields(u.User)
	return join(" ",
		option{"Missing in headscale.", u.User.Id == ""},
		option{"Has no role.", u.Account.Id == ""},
		option{"Has a leftover " + fields + ".", fields != ""},
	)
}

func userRepairs(u backend.User) []string {
	fields := profileFields(u.User)
	return enabled(
		option{"Recreate them in headscale with the same role and token", u.User.Id == ""},
		option{"Give them this role and a login token", u.Account.Id == ""},
		option{"Remove their " + fields, fields != ""},
		option{"Break policy rules that use their email or OIDC link", u.Email != "" || u.Provider == v0.UserProviderOidc},
	)
}

func profileFields(u v0.User) string {
	return join(", ",
		option{"email", u.Email != ""},
		option{"display name", u.DisplayName != ""},
		option{"profile picture", u.ProfilePicUrl != ""},
		option{"OIDC link", u.Provider == v0.UserProviderOidc},
	)
}
