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

	"github.com/a-h/templ"
	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/ui"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	"github.com/juanfont/headscale/hscontrol/types"
	"github.com/oapi-codegen/nullable"
)

var (
	out      = flag.String("out", "site", "directory to write the site to")
	relative = strings.NewReplacer(`"/aio/"`, `"aio/nodes/"`, `"/aio/`, `"aio/`, `'/aio/`, `'aio/`)
	href     = regexp.MustCompile(`href="(aio/[^"]*[^"/])"`)
	toast    = regexp.MustCompile(`data-toast="([^"]+)"`)
)

var replies = map[string]string{
	"invalid":    render(auth.User{}, ui.ErrorToast("name is not a valid username: at least 2 characters, starting with a letter or a digit")),
	"key":        render(auth.User{}, ui.KeySecret("hskey-auth-demo-not-a-real-key")),
	"token":      render(auth.User{}, ui.Secret("hsaio_DEMO-NOT-A-REAL-TOKEN")),
	"restarting": render(auth.User{}, ui.Restarting()),
}

func main() {
	flag.Parse()

	d := newData()
	admin := d.users[0]
	fresh := data{users: []auth.User{user("1", auth.Admin, 0)}, names: map[string]string{"1": "admin"}}
	allPages := sitePages(d, admin)

	addSite("fresh", admin, sitePages(fresh, admin), allPages, "not found")
	for _, u := range d.users {
		if u.Can(auth.LogIn) {
			addSite(string(u.Role), u, sitePages(d, u), allPages, "not allowed")
		}
	}

	write("index.html", `<meta http-equiv="refresh" content="0; url=admin/aio/nodes/"/>`)
}

func addSite(site string, u auth.User, pages, allPages map[string]templ.Component, missing string) {
	addPage(site, "/aio/login", auth.User{}, ui.Login())
	addPage(site, "/aio/setup", auth.User{}, ui.Setup())

	for path := range allPages {
		page, ok := pages[path]
		if !ok {
			page = ui.Error(missing)
		}

		addPage(site, path, u, page)
	}
}

func addPage(site, path string, u auth.User, page templ.Component) {
	base := strings.Repeat("../", strings.Count(path, "/"))
	insert := strings.NewReplacer(`<meta charset="utf-8">`, `<meta charset="utf-8">`+render(u, head(base)), "</body>", render(u, menu(site, path))+"</body>")
	write(site+path+"/index.html", insert.Replace(render(u, page)))
}

func render(u auth.User, c templ.Component) string {
	cfg := types.Config{ServerURL: serverURL, Node: types.NodeConfig{DeviceApproval: true}}
	html, err := templ.ToGoHTML(ui.WithConfig(auth.WithUser(context.Background(), u), cfg), c)
	if err != nil {
		log.Fatal(err)
	}

	s := href.ReplaceAllString(relative.Replace(string(html)), `href="$1/"`)
	return toast.ReplaceAllString(s, `data-toast="$1 (demo, nothing is saved)"`)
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

func sitePages(d data, u auth.User) map[string]templ.Component {
	nodes := map[string]int64{}
	for _, n := range d.nodes {
		nodes[hs.OwnerID(n.Owner)]++
	}

	accounts := map[string]auth.User{}
	var users []v0.User
	for _, o := range d.users {
		accounts[o.Id] = o
		users = append(users, v0.User{Id: o.Id, Name: d.names[o.Id], NodeCount: nodes[o.Id]})
	}

	allowed := func(p auth.Permission) []v0.User {
		return slices.DeleteFunc(slices.Clone(users), func(o v0.User) bool { return !u.CanFor(p, accounts[o.Id]) })
	}

	keys := slices.DeleteFunc(slices.Clone(d.keys), func(k v0.AuthKey) bool {
		return !u.CanFor(auth.ViewKeys, accounts[hs.OwnerID(k.Owner)])
	})

	if !u.CanForAll(auth.ManageTags) {
		d.tags = nil
	}

	pages := map[string]templ.Component{
		"/aio/nodes": ui.Nodes(d.nodes, d.devices, d.tags),
		"/aio/keys":  ui.Keys(keys, allowed(auth.CreateKeys), d.tags),
		"/aio/users": ui.Users(users, accounts),
		"/aio/ssh-check/demo": ui.SSHCheck(&v0.AuthRequest{
			Id:          "demo",
			Source:      nullable.NewNullableWithValue(v0.SSHCheckNodeReference{Name: "thinkpad"}),
			Destination: nullable.NewNullableWithValue(v0.SSHCheckNodeReference{Name: "router"}),
		}),
		"/aio/recovery":    ui.Unavailable(),
		"/aio/unavailable": ui.Unavailable(),
		"/aio/error":       ui.Error("not found"),
	}

	if u.Can(auth.RegisterDevices) {
		pages["/aio/register/demo"] = ui.Register(&v0.AuthRequest{Id: "demo", Hostname: "john-laptop"}, allowed(auth.RegisterDevices))
	}

	if u.Can(auth.EditSettings) {
		pages["/aio/recovery"] = ui.Recovery(configFailure, brokenConfig, policy)
		pages["/aio/config"] = ui.Config(config)
		pages["/aio/policy"] = ui.Policy(policy)
	}

	if u.Can(auth.RemediatePending) {
		pages["/aio/pending"] = ui.Pending(d.unassigned, d.unsupported, d.orphaned, d.joinKeys, d.memberAPIKeys, map[string]auth.Role{"3": auth.Member})
	}

	for _, n := range d.nodes {
		device := d.devices[n.Id]
		pages["/aio/nodes/"+n.Id] = ui.Node(&n, &device, d.tags, accounts[hs.OwnerID(n.Owner)])
		if u.Can(auth.UseSSH) && device.SshEnabled != nil {
			pages["/aio/nodes/"+n.Id+"/ssh"] = ui.SSH(&n, "root", "")
		}
	}

	for _, k := range keys {
		nodes := slices.DeleteFunc(slices.Clone(d.nodes), func(n v0.Node) bool {
			id, _ := n.AuthKeyId.Get()
			return id != k.Id
		})

		pages["/aio/keys/"+k.Id] = ui.Key(&k, nodes)
	}

	for _, o := range allowed(auth.ViewUsers) {
		var apiKeys []v0.APIKey
		if accounts[o.Id].Role == auth.Service {
			apiKeys = d.apiKeys
		}

		pages["/aio/users/"+o.Id] = ui.User(o, accounts[o.Id], apiKeys)
	}

	return pages
}
