package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/oapi-codegen/nullable"
	g "maragu.dev/gomponents"
)

var (
	out      = flag.String("out", "site", "directory to write the site to")
	relative = strings.NewReplacer(`"/aio/"`, `"aio/nodes/"`, `"/aio/`, `"aio/`, `'/aio/`, `'aio/`)
	href     = regexp.MustCompile(`href="(aio/[^"]*[^"/])"`)
	toast    = regexp.MustCompile(`data-toast="([^"]+)"`)
)

var replies = map[string]string{
	"invalid":    render(auth.Account{}, ui.ErrorToast("name is not a valid username: at least 2 characters, starting with a letter or a digit")),
	"key":        render(auth.Account{}, ui.KeySecret("hskey-auth-demo-not-a-real-key")),
	"token":      render(auth.Account{}, ui.Secret("hsaio_DEMO-NOT-A-REAL-TOKEN")),
	"restarting": render(auth.Account{}, ui.Restarting()),
}

func main() {
	flag.Parse()

	d := newData()
	admin := d.users[0]
	allPages := sitePages(d, admin)

	seen := map[auth.Role]bool{}
	for _, u := range d.users {
		if seen[u.Role] {
			continue
		}

		seen[u.Role] = true
		pages := sitePages(d, u)
		addSite(string(u.Role), u, pages, allPages, "not allowed")

		fresh := data{users: []auth.Account{admin}, names: d.names}
		if u.Id != admin.Id {
			fresh.users = append(fresh.users, u)
		}

		freshPages := sitePages(fresh, u)
		for path := range pages {
			if _, ok := freshPages[path]; !ok {
				freshPages[path] = ui.Error("not found")
			}
		}

		addSite(string(u.Role)+"-fresh", u, freshPages, allPages, "not allowed")
	}

	write("index.html", `<meta http-equiv="refresh" content="0; url=admin/aio/nodes/"/>`)
}

func addSite(site string, u auth.Account, pages, allPages map[string]ui.Page, missing string) {
	addPage(site, "/aio/login", auth.Account{}, ui.Login())
	addPage(site, "/aio/setup", auth.Account{}, ui.Setup())

	for path := range allPages {
		page, ok := pages[path]
		if !ok {
			page = ui.Error(missing)
		}

		addPage(site, path, u, page)
	}
}

func addPage(site, path string, u auth.Account, page ui.Page) {
	base := strings.Repeat("../", strings.Count(path, "/"))
	insert := strings.NewReplacer(`<meta charset="utf-8">`, `<meta charset="utf-8">`+renderNode(head(base)), "</body>", renderNode(menu(site, path))+"</body>")
	write(site+path+"/index.html", insert.Replace(render(u, page)))
}

func render(u auth.Account, page ui.Page) string {
	cfg := types.Config{ServerURL: serverURL, Node: types.NodeConfig{DeviceApproval: true}}
	s := renderNode(page(ui.WithConfig(auth.WithAccount(context.Background(), u), cfg)))
	return toast.ReplaceAllString(s, `data-toast="$1 (demo, nothing is saved)"`)
}

func renderNode(n g.Node) string {
	var b strings.Builder
	if err := n.Render(&b); err != nil {
		log.Fatal(err)
	}

	return href.ReplaceAllString(relative.Replace(b.String()), `href="$1/"`)
}

func write(name, content string) {
	path := filepath.Join(*out, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		log.Fatal(err)
	}
}

func sitePages(d data, u auth.Account) map[string]ui.Page {
	nodes := map[string]int64{}
	for _, n := range d.nodes {
		nodes[n.Owner.GetOrEmpty().User.GetOrEmpty().Id]++
	}

	var users []backend.User
	for _, o := range d.users {
		users = append(users, backend.User{Id: o.Id, User: v0.User{Id: o.Id, Name: d.names[o.Id], NodeCount: nodes[o.Id]}, Account: o})
	}

	if !u.AtLeast(auth.Admin) {
		d.tags = nil
	}

	pages := map[string]ui.Page{
		"/aio/nodes": ui.Nodes(d.nodes, d.devices, d.tags),
		"/aio/keys":  ui.Keys(d.keys, users, d.tags),
		"/aio/users": ui.Users(users),
		"/aio/ssh-check/demo": ui.SSHCheck(&v0.AuthRequest{
			Id:          "demo",
			Source:      nullable.NewNullableWithValue(v0.SSHCheckNodeReference{Name: "thinkpad"}),
			Destination: nullable.NewNullableWithValue(v0.SSHCheckNodeReference{Name: "router"}),
		}),
		"/aio/recovery":    ui.Unavailable(),
		"/aio/unavailable": ui.Unavailable(),
		"/aio/error":       ui.Error("not found"),
	}

	if u.AtLeast(auth.Member) {
		pages["/aio/register/demo"] = ui.Register(&v0.AuthRequest{Id: "demo", Hostname: "john-laptop"}, users)
	}

	if u.AtLeast(auth.Admin) {
		pages["/aio/recovery"] = ui.Recovery(configFailure, brokenConfig, policy)
		pages["/aio/config"] = ui.Config(config)
		pages["/aio/policy"] = ui.Policy(policy)
	}

	if u.AtLeast(auth.Admin) {
		pages["/aio/pending"] = ui.Pending(ui.PendingItems{Users: d.unassigned, Unsupported: d.unsupported, Orphans: d.orphaned, JoinKeys: d.joinKeys, APIKeys: d.memberAPIKeys, Accounts: map[string]auth.Account{"3": {Id: "3", Role: auth.Member}}})
	}

	for _, n := range d.nodes {
		device := d.devices[n.Id]
		pages["/aio/nodes/"+n.Id] = ui.Node(&n, &device, d.tags)
		if u.AtLeast(auth.Admin) && device.SshEnabled != nil {
			pages["/aio/nodes/"+n.Id+"/ssh"] = ui.SSH(&n, "root", "")
		}
	}

	for _, k := range d.keys {
		nodes := slices.DeleteFunc(slices.Clone(d.nodes), func(n v0.Node) bool {
			id, _ := n.AuthKeyId.Get()
			return id != k.Id
		})

		pages["/aio/keys/"+k.Id] = ui.Key(&k, nodes)
	}

	for _, o := range users {
		var apiKeys []v0.APIKey
		if o.AtLeast(auth.Admin) && u.AtLeast(auth.Admin) {
			apiKeys = d.apiKeys
		}

		pages["/aio/users/"+o.Id] = ui.User(o.User, o.Account, apiKeys)
	}

	return pages
}
