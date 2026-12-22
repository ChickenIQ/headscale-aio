package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/web/ui"
	api "github.com/juanfont/headscale/gen/client/headscale/v0"
	apiv2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

const serverURL = "https://headscale.example.com"

const script = `<script>
	const show = () => {
		const doc = new DOMParser().parseFromString(pages[location.hash.slice(1)] ?? pages['/ui/nodes'], 'text/html')
		document.title = doc.title
		document.body.replaceWith(doc.body)
		document.body.querySelectorAll('script').forEach(old => {
			const s = document.createElement('script')
			s.textContent = old.textContent
			old.replaceWith(s)
		})

		document.querySelector('header a[href="/ui/"]')?.insertAdjacentHTML('beforeend', ' <span class="badge" data-variant="secondary">DEMO</span>')
		scrollTo(0, 0)
	}

	document.addEventListener('click', e => {
		const a = e.target.closest('a[href^="/ui/"]')
		if (!a) return

		e.preventDefault()
		location.hash = a.getAttribute('href') === '/ui/' ? '/ui/nodes' : a.getAttribute('href')
	}, true)

	let last = 0
	document.addEventListener('submit', e => {
		e.preventDefault()
		e.target.closest('dialog')?.close()
		if (Date.now() - last < 3000) return

		last = Date.now()
		document.getElementById('toaster').toast({category: 'info', title: 'This is a demo', description: 'Nothing is saved.'})
	}, true)

	addEventListener('hashchange', show)
	addEventListener('DOMContentLoaded', show)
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
	out = flag.String("out", "site", "directory to write the site to")
	now = time.Now()
)

func main() {
	device := &apiv2.Device{SshEnabled: new(true), Distro: &apiv2.Distro{Name: "ubuntu", Version: "24.04"}, ClientConnectivity: &apiv2.ClientConnectivity{ClientSupports: apiv2.ClientSupports{Udp: true, Ipv6: true}, Endpoints: []string{"203.0.113.7:41641", "192.168.1.20:41641"}}}

	flag.Parse()

	admin := accounts.Account{UserID: "1", Name: "admin@example.com", Role: accounts.Admin, LastSeen: now}
	users := []accounts.Account{
		admin,
		{UserID: "2", Name: "john@example.com", Role: accounts.Member, LastSeen: now.Add(-3 * time.Hour)},
		{UserID: "3", Name: "jane@example.com", Role: accounts.Viewer, LastSeen: now.Add(-9 * 24 * time.Hour)},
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
	nodes[0].Expiry.SetNull()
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

	tags := []api.Tag{{Tag: "tag:server", InPolicy: true}, {Tag: "tag:web", InPolicy: true}, {Tag: "tag:ci", InPolicy: true}}

	pages := map[string]templ.Component{
		"/ui/nodes":  ui.Nodes(nodes, map[string]apiv2.Device{"4": *device}, tags, serverURL),
		"/ui/keys":   ui.Keys(keys, nil, users, tags, true),
		"/ui/users":  ui.Users(users, map[string]int{"1": 1, "2": 2, "3": 1}),
		"/ui/policy": ui.Policy(policy),
		"/ui/config": ui.Config(config, serverURL),
	}

	for _, n := range nodes {
		pages["/ui/nodes/"+n.Id] = ui.Node(&n, device, tags, true, true)
	}

	for _, u := range users {
		pages["/ui/users/"+u.UserID] = ui.User(u, nil)
	}

	ctx := accounts.WithAccount(context.Background(), admin)
	html := map[string]string{}
	for path, page := range pages {
		var b strings.Builder
		if err := page.Render(ctx, &b); err != nil {
			log.Fatal(err)
		}

		html[path] = b.String()
	}

	data, err := json.Marshal(html)
	if err != nil {
		log.Fatal(err)
	}

	site := htmx.ReplaceAllString(html["/ui/nodes"], "")
	if site == html["/ui/nodes"] || !strings.Contains(site, "</body>") {
		log.Fatal("demo: page layout changed, update cmd/demo")
	}

	site = strings.Replace(site, "</head>", "<style>.url-warning { display: none !important; }</style></head>", 1)
	site = strings.Replace(site, "</body>", "<script>const pages = "+string(data)+"</script>"+script+"</body>", 1)

	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(*out, "index.html"), []byte(site), 0o644); err != nil {
		log.Fatal(err)
	}
}

var htmx = regexp.MustCompile(`<script src="[^"]*htmx[^"]*"[^>]*></script>`)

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
