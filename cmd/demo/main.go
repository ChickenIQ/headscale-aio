package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/oapi-codegen/nullable"
)

const serverURL = "https://headscale.example.com"

const script = `<script>
document.addEventListener('submit', e => {
	e.preventDefault()
	e.target.closest('dialog')?.close()
	document.getElementById('toaster').toast({category: 'info', title: 'This is a demo', description: 'Nothing is saved.'})
}, true)
</script>`

const policy = `{
	// Only admins can tag servers.
	"tagOwners": {
		"tag:server": ["admin@example.com"],
	},
	"acls": [
		// Admins can access everything.
		{"action": "accept", "src": ["admin@example.com"], "dst": ["*:*"]},
		// Users can access their own devices and the web servers.
		{"action": "accept", "src": ["autogroup:member"], "dst": ["autogroup:self:*", "tag:server:80,443"]},
	],
}
`

const config = `{
	"server_url": "https://headscale.example.com",
	"prefixes": {
		"v4": "100.64.0.0/10",
		"v6": "fd7a:115c:a1e0::/48",
	},
	"dns": {
		"magic_dns": true,
		"base_domain": "tail.example.com",
		"nameservers": {"global": ["1.1.1.1", "9.9.9.9"]},
	},
	"log": {"level": "info"},
}
`

var (
	out  = flag.String("out", "site", "directory to write the site to")
	base = flag.String("base", "", "path the site is served under, like /headscale-aio")
	now  = time.Now()
)

func main() {
	flag.Parse()

	admin := accounts.Account{UserID: "1", Name: "admin@example.com", Role: accounts.Admin}
	users := []accounts.Account{
		admin,
		{UserID: "2", Name: "john@example.com", Role: accounts.Member},
		{UserID: "3", Name: "jane@example.com", Role: accounts.Viewer},
	}

	nodes := []api.Node{
		node(1, "nas", "linux", tags("tag:server"), 0),
		node(2, "web-1", "linux", tags("tag:server"), 0),
		node(3, "web-2", "linux", tags("tag:server"), 3*time.Hour),
		node(4, "router", "linux", tags("tag:server"), 0),
		node(5, "john-macbook", "macOS", user(users[1]), 0),
		node(6, "john-iphone", "iOS", user(users[1]), 26*time.Hour),
		node(7, "jane-pc", "windows", user(users[2]), 15*time.Minute),
		node(8, "thinkpad", "linux", user(users[0]), 40*24*time.Hour),
	}
	nodes[3].AdvertisedRoutes = []string{"0.0.0.0/0", "::/0", "192.168.1.0/24"}
	nodes[3].EnabledRoutes = []string{"192.168.1.0/24"}
	nodes[6].Approved = false
	nodes[7].Expired = true
	nodes[7].Expiry = nullable.NewNullableWithValue(now.Add(-3 * 24 * time.Hour))

	keys := []api.AuthKey{
		key(1, "7f3a91c2e04b", tags("tag:server"), api.AuthKeyStateValid, "Servers", true, false, 30*24*time.Hour),
		key(2, "c58e2d10a9f7", user(users[1]), api.AuthKeyStateUsed, "John's phone", false, false, 20*time.Hour),
		key(3, "4b6e0f83d2a1", tags("tag:server"), api.AuthKeyStateValid, "CI runners", true, true, 100*365*24*time.Hour),
		key(4, "e1d97a5c3b08", user(users[2]), api.AuthKeyStateRevoked, "", false, false, 6*24*time.Hour),
		key(5, "92ac4f17be6d", tags("tag:server"), api.AuthKeyStateExpired, "Old servers", true, false, -3*24*time.Hour),
	}
	keys[0].Preapproved = true

	pages := map[string]templ.Component{
		"":          ui.Nodes(nodes, serverURL),
		"ui":        ui.Nodes(nodes, serverURL),
		"ui/nodes":  ui.Nodes(nodes, serverURL),
		"ui/keys":   ui.Keys(keys, users, true),
		"ui/users":  ui.Users(users),
		"ui/policy": ui.Policy(policy),
		"ui/config": ui.Config(config),
	}
	for _, n := range nodes {
		pages["ui/nodes/"+n.Id] = ui.Node(&n, true)
	}
	for _, u := range users {
		pages["ui/users/"+u.UserID] = ui.User(u)
	}

	ctx := accounts.WithAccount(context.Background(), admin)
	for path, page := range pages {
		write(ctx, path, page)
	}
	write(context.Background(), "ui/login", ui.Login())
	write(context.Background(), "ui/setup", ui.Setup(serverURL))
}

func write(ctx context.Context, path string, page templ.Component) {
	var b strings.Builder
	if err := page.Render(ctx, &b); err != nil {
		log.Fatal(err)
	}

	html := strings.NewReplacer(
		`href="/ui/`, `href="`+*base+`/ui/`,
		`action="/ui/`, `action="`+*base+`/ui/`,
		"</body>", script+"</body>",
		">headscale-aio</a>", `>headscale-aio <span class="badge" data-variant="secondary">DEMO</span></a>`,
	).Replace(b.String())

	file := filepath.Join(*out, path, "index.html")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(file, []byte(html), 0o644); err != nil {
		log.Fatal(err)
	}
}

func node(id int, name, os string, owner nullable.Nullable[api.Owner], seen time.Duration) api.Node {
	return api.Node{
		Id:                 fmt.Sprint(id),
		Name:               name,
		Hostname:           name,
		Fqdn:               name + ".tail.example.com",
		Os:                 os,
		ClientVersion:      "1.90.0",
		Addresses:          []string{fmt.Sprintf("100.64.0.%d", id), fmt.Sprintf("fd7a:115c:a1e0::%d", id)},
		Owner:              owner,
		LastSeen:           nullable.NewNullableWithValue(now.Add(-seen)),
		Created:            now.Add(-60 * 24 * time.Hour),
		Expiry:             nullable.NewNullableWithValue(now.Add(120 * 24 * time.Hour)),
		ConnectedToControl: seen == 0,
		Approved:           true,
	}
}

func key(id int, prefix string, owner nullable.Nullable[api.Owner], state api.AuthKeyState, desc string, reusable, ephemeral bool, expiry time.Duration) api.AuthKey {
	return api.AuthKey{
		Id:          fmt.Sprint(id),
		Prefix:      prefix,
		Owner:       owner,
		State:       state,
		Description: desc,
		Reusable:    reusable,
		Ephemeral:   ephemeral,
		Expiry:      nullable.NewNullableWithValue(now.Add(expiry)),
	}
}

func user(a accounts.Account) nullable.Nullable[api.Owner] {
	u := api.OwnerUser{Id: a.UserID, Name: a.Name}
	return nullable.NewNullableWithValue(api.Owner{Tags: []string{}, User: nullable.NewNullableWithValue(u)})
}

func tags(t ...string) nullable.Nullable[api.Owner] {
	return nullable.NewNullableWithValue(api.Owner{Tags: t, User: nullable.NewNullNullable[api.OwnerUser]()})
}
