package main

import (
	"fmt"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	"github.com/oapi-codegen/nullable"
)

var now = time.Now()

const serverURL = "https://headscale.example.com"

const policy = `{
	// Only admins can tag nodes.
	"tagOwners": {
		"tag:server": ["admin@"],
		"tag:web": ["admin@"],
		"tag:ci": ["admin@"],
	},
	"acls": [
		// Admins can access everything.
		{"action": "accept", "src": ["admin@"], "dst": ["*:*"]},
		// Users can access their own devices and the web servers.
		{"action": "accept", "src": ["autogroup:member"], "dst": ["autogroup:self:*", "tag:web:80,443"]},
		// CI runners can deploy to the web servers.
		{"action": "accept", "src": ["tag:ci"], "dst": ["tag:web:22"]},
	],
	"ssh": [
		// Admins can SSH into servers after confirming with their token.
		{"action": "check", "src": ["admin@"], "dst": ["tag:server", "tag:web"], "users": ["root", "autogroup:nonroot"]},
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
	// New devices wait for an admin.
	"node": {"device_approval": true},
	"log": {"level": "info"},
}
`

const brokenConfig = `{
	"server_url": "headscale.example.com",
	"dns": {
		"magic_dns": true,
		"base_domain": "tail.example.com",
	},
}
`

const configFailure = `Fatal config error: server_url is missing a scheme
  current: server_url: "headscale.example.com"
  hint: prefix the URL with https:// (recommended) or http://`

const (
	day   = 24 * time.Hour
	never = 100 * 365 * day
)

type data struct {
	users         []auth.User
	nodes         []v0.Node
	devices       map[string]v2.Device
	tags          []v0.Tag
	keys          []v0.AuthKey
	apiKeys       []v0.APIKey
	unassigned    []v0.User
	unsupported   []v0.User
	orphaned      []auth.Account
	joinKeys      []v0.AuthKey
	memberAPIKeys []v0.APIKey
}

func newData() data {
	server, web, ci := tagged("tag:server"), tagged("tag:web"), tagged("tag:ci")
	admin, jane, john, guest, deploy := owned("1", "admin"), owned("2", "jane"), owned("3", "john"), owned("4", "guest"), owned("5", "deploy")

	d := data{
		devices: map[string]v2.Device{},
		tags:    []v0.Tag{{Tag: "tag:server", InPolicy: true}, {Tag: "tag:web", InPolicy: true}, {Tag: "tag:ci", InPolicy: true}},
		users: []auth.User{
			user("1", "admin", auth.Admin, 1, 0),
			user("2", "jane", auth.Manager, 2, 20*time.Minute),
			user("3", "john", auth.Member, 2, 3*time.Hour),
			user("4", "guest", auth.Viewer, 0, 9*day),
			user("5", "deploy", auth.Service, 0, never),
		},
		nodes: []v0.Node{
			node(1, "jane-tablet", "android", jane, "", 0),
			node(2, "router", "linux", server, "1", 0),
			node(3, "nas", "linux", server, "1", 0),
			node(4, "web-1", "linux", web, "5", 0),
			node(5, "web-2", "linux", web, "5", 0),
			node(6, "runner-1", "linux", ci, "2", 0),
			node(7, "john-macbook", "macOS", john, "", 0),
			node(8, "jane-pc", "windows", jane, "", 0),
			node(9, "john-iphone", "iOS", john, "3", 26*time.Hour),
			node(10, "backup", "linux", server, "1", 3*time.Hour),
			node(11, "thinkpad", "linux", admin, "", 40*day),
			node(12, "old_printer", "linux", server, "", 60*day),
		},
		keys: []v0.AuthKey{
			key(1, "7f3a91c2e04b", server, v0.AuthKeyStateValid, "Servers", 30*day),
			key(2, "4b6e0f83d2a1", ci, v0.AuthKeyStateValid, "CI runners", never),
			key(3, "c58e2d10a9f7", john, v0.AuthKeyStateUsed, "John's phone", 20*time.Hour),
			key(4, "e1d97a5c3b08", guest, v0.AuthKeyStateRevoked, "", 6*day),
			key(5, "92ac4f17be6d", web, v0.AuthKeyStateExpired, "Old web servers", -3*day),
		},
		apiKeys: []v0.APIKey{
			apiKey(1, "b7d04e9a62c1", deploy, v0.APIKeyStateValid, 60*day, 5*time.Minute),
			apiKey(2, "03f8c5a17de4", deploy, v0.APIKeyStateExpired, -12*day, 13*day),
		},

		unassigned: []v0.User{{Id: "6", Name: "contractor", Provider: v0.UserProviderLocal, NodeCount: 1}},
		unsupported: []v0.User{
			{Id: "4", Name: "guest", Provider: v0.UserProviderLocal, Email: "guest@example.com"},
			{Id: "7", Name: "intern", Provider: "oidc", DisplayName: "Intern"},
			{Id: "9", Name: "partner", Provider: "oidc"},
		},
		orphaned:      []auth.Account{{ID: "8", Role: auth.Member}},
		joinKeys:      []v0.AuthKey{key(6, "5ce21b90f7a3", owned("6", "contractor"), v0.AuthKeyStateValid, "", 2*day)},
		memberAPIKeys: []v0.APIKey{apiKey(3, "d19a6f3c80b5", john, v0.APIKeyStateValid, 30*day, 2*day)},
	}

	d.keys[0].Reusable, d.keys[0].Preapproved = true, true
	d.keys[1].Reusable, d.keys[1].Ephemeral, d.keys[1].Preapproved = true, true, true
	d.keys[3].Revoked = nullable.NewNullableWithValue(now.Add(-2 * day))
	d.keys[4].Reusable = true

	byName := map[string]*v0.Node{}
	for i, n := range d.nodes {
		byName[n.Name] = &d.nodes[i]
		d.devices[n.Id] = device(i+1, n.Os)
	}

	byName["jane-tablet"].Approved = false
	byName["router"].AdvertisedRoutes = []string{"0.0.0.0/0", "::/0", "192.168.1.0/24", "192.168.20.0/24"}
	byName["router"].EnabledRoutes = []string{"0.0.0.0/0", "::/0", "192.168.1.0/24", "10.0.0.0/24"}
	byName["nas"].AdvertisedRoutes = []string{"0.0.0.0/0", "::/0", "192.168.50.0/24"}
	byName["nas"].EnabledRoutes = []string{"192.168.50.0/24"}
	byName["old_printer"].Problems = []string{"node_name_invalid"}
	byName["web-2"].UpdateAvailable, byName["web-2"].ClientVersion = true, "1.88.3"
	byName["runner-1"].Ephemeral = true
	byName["thinkpad"].Expired = true
	byName["thinkpad"].Expiry = nullable.NewNullableWithValue(now.Add(-3 * day))

	return d
}

func user(id, name string, role auth.Role, nodes int64, seen time.Duration) auth.User {
	u := auth.User{Account: auth.Account{ID: id, Role: role}, User: v0.User{Id: id, Name: name, NodeCount: nodes}}
	if seen != never {
		u.LastSeen = now.Add(-seen)
	}

	return u
}

func node(id int, name, os string, owner v0.UserOrTags, key string, seen time.Duration) v0.Node {
	n := v0.Node{
		Id:                 fmt.Sprint(id),
		Name:               name,
		Hostname:           name,
		Fqdn:               name + ".tail.example.com",
		Os:                 os,
		ClientVersion:      "1.90.0",
		Addresses:          []string{fmt.Sprintf("100.64.0.%d", id), fmt.Sprintf("fd7a:115c:a1e0::%x", id)},
		Owner:              owner,
		LastSeen:           nullable.NewNullableWithValue(now.Add(-seen)),
		Created:            now.Add(-time.Duration(90-id*7) * day),
		Expiry:             nullable.NewNullableWithValue(now.Add(time.Duration(90+id*7) * day)),
		RegisterMethod:     v0.NodeRegisterMethodCli,
		ConnectedToControl: seen == 0,
		Approved:           true,
	}

	if key != "" {
		n.RegisterMethod = v0.NodeRegisterMethodAuthKey
		n.AuthKeyId = nullable.NewNullableWithValue(key)
		n.CreatedBy = nullable.NewNullableWithValue(v0.UserReference{Id: "1", LoginName: "admin"})
	}

	if len(owner.GetOrEmpty().Tags) > 0 {
		n.Expiry.SetNull()
	}

	return n
}

func device(id int, os string) v2.Device {
	d := v2.Device{
		BlocksIncomingConnections: os == "windows",
		ClientConnectivity: &v2.ClientConnectivity{
			ClientSupports:        v2.ClientSupports{Udp: true, Ipv6: id%2 == 0, Upnp: os == "windows"},
			MappingVariesByDestIP: os == "windows",
			Endpoints:             []string{fmt.Sprintf("203.0.113.%d:41641", id), fmt.Sprintf("192.168.1.%d:41641", 20+id)},
		},
	}

	if os == "iOS" {
		d.ClientConnectivity = &v2.ClientConnectivity{}
	}

	if os == "linux" {
		d.SshEnabled = new(true)
		d.Distro = &v2.Distro{Name: "debian", Version: "13"}
	}

	return d
}

func key(id int, prefix string, owner v0.UserOrTags, state v0.AuthKeyState, desc string, expiry time.Duration) v0.AuthKey {
	k := v0.AuthKey{
		Id:          fmt.Sprint(id),
		Prefix:      prefix,
		Owner:       owner,
		State:       state,
		Description: desc,
		Created:     nullable.NewNullableWithValue(now.Add(-95 * day)),
		Expiry:      nullable.NewNullableWithValue(now.Add(expiry)),
	}

	if state != v0.AuthKeyStateRevoked {
		k.FirstUsed = nullable.NewNullableWithValue(now.Add(-83 * day))
	}

	return k
}

func apiKey(id int, prefix string, owner v0.UserOrTags, state v0.APIKeyState, expiry, seen time.Duration) v0.APIKey {
	return v0.APIKey{
		Id:       fmt.Sprint(id),
		Prefix:   prefix,
		Owner:    owner,
		State:    state,
		Expiry:   nullable.NewNullableWithValue(now.Add(expiry)),
		LastSeen: nullable.NewNullableWithValue(now.Add(-seen)),
	}
}

func owned(id, name string) v0.UserOrTags {
	u := v0.OwnerUser{Id: id, Name: name, LoginName: name}
	return nullable.NewNullableWithValue(v0.Owner{Tags: []string{}, User: nullable.NewNullableWithValue(u)})
}

func tagged(tag string) v0.UserOrTags {
	return nullable.NewNullableWithValue(v0.Owner{Tags: []string{tag}, User: nullable.NewNullNullable[v0.OwnerUser]()})
}
