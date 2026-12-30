package ui

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/dustin/go-humanize"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	v2 "github.com/juanfont/headscale/gen/client/v2"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Login() Page {
	return func(ctx context.Context) g.Node {
		return layout(ctx, "Log In", "",
			centered(
				wordmark(),
				formCard("Log In", "Use the token you were given.", "",
					tokenField("Token", "current-password"),
					button("", "Log In"),
				),
			),
		)
	}
}

func Setup() Page {
	return func(ctx context.Context) g.Node {
		return layout(ctx, "Set Up", "",
			centered(
				wordmark(),
				formCard("Set Up headscale-aio", "Create the first admin.", "",
					tokenField("Setup Token", "off"),
					textField("Username", "name", "admin"),
					field("Server URL", "server_url",
						h.Input(h.ID("server_url"), h.Class("input"), h.Type("url"), h.Name("server_url"), h.Placeholder("https://headscale.example.com"), h.SpellCheck("false")),
					),
					h.Script(g.Raw("document.getElementById('server_url').value = location.origin")),
					button("", "Setup"),
				),
			),
		)
	}
}

func Register(req *v0.AuthRequest, users []backend.User) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		return layout(ctx, "Add Device", "/aio/nodes",
			centered(
				formCard("Add "+req.Hostname+"?", joinText(config(ctx).Node.DeviceApproval), "Device added",
					g.If(len(users) > 1, userSelect(a, users)),
					decide("Add Device"),
				),
			),
			form("delete", "/aio/register/"+req.Id, "Request rejected", h.ID("reject")),
		)
	}
}

func SSHCheck(req *v0.AuthRequest) Page {
	return func(ctx context.Context) g.Node {
		src, _ := req.Source.Get()
		dst, _ := req.Destination.Get()
		return layout(ctx, "Allow SSH", "/aio/nodes",
			centered(
				formCard("Allow SSH? ("+src.Name+" → "+dst.Name+")", "Enter your token to confirm it's you.", "SSH allowed",
					tokenField("Token", "current-password"),
					decide("Allow"),
				),
			),
			form("delete", "/aio/ssh-check/"+req.Id, "Request rejected", h.ID("reject"), h.Data("destination", dst.Id)),
		)
	}
}

func Nodes(nodes []v0.Node, devices map[string]v2.Device, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		var list g.Node = empty("No Nodes Yet", "Nodes show up here once a device joins your tailnet.")
		if len(nodes) > 0 {
			list = g.Group{
				filters("node", len(nodes), ownerFilter(nodes, func(n v0.Node) v0.UserOrTags { return n.Owner }),
					filter{"route", "Route", []choice{{"exit", "Exit Node"}, {"subnets", "Subnets"}}, false},
					filter{"status", "Status", choices("pending", "online", "offline", "expired"), false}),
				table([]string{"Name", "Addresses", "Owner", "Status"}, g.Map(nodes, func(n v0.Node) g.Node { return nodeRow(n, devices[n.Id]) })...),
			}
		}

		return layout(ctx, "Nodes", "/aio/nodes",
			heading("Nodes", "",
				g.If(auth.CurrentAccount(ctx).AtLeast(auth.Member), g.Group{
					command("add-node", "show-modal", "", "Add Node"),
					modal("add-node", "any",
						h.Div(
							h.Header(
								h.H2(g.Text("Add a Node")),
								h.P(g.Text("Run this on the device, then open the link it prints.")),
							),
							h.Section(joinCommand(config(ctx).ServerURL, "", tags)),
							h.Footer(h.Class("sm:justify-between"),
								h.A(h.Href("/aio/keys"), h.Class("btn"), h.Data("variant", "outline"), g.Text("Keys")),
								command("add-node", "close", "outline", "Close"),
							),
						),
					),
				}),
			),
			list,
		)
	}
}

func nodeRow(n v0.Node, d v2.Device) g.Node {
	s := status(n)
	lastSeen := since(get(n.LastSeen))
	system, routes := distro(&n, &d), subnets(n.AdvertisedRoutes)
	var state g.Node = statusDot(s)
	if s == "offline" {
		state = h.Span(h.Class("inline-flex items-center gap-2 text-muted-foreground"), dot(s), g.Text(lastSeen))
	}

	return h.Tr(h.Data("owner", ownerKey(n.Owner)), h.Data("status", s), h.Data("route", routeKinds(n.AdvertisedRoutes)),
		h.Td(h.Data("sort", n.Name),
			h.A(h.Href("/aio/nodes/"+n.Id), h.Class("sr-only"), g.Text(n.Name)),
			h.Span(h.Class("font-medium"), g.Attr("data-copy"),
				g.Text(n.Name),
				h.Span(h.Class("font-normal text-muted-foreground"), g.Text(strings.TrimPrefix(n.Fqdn, n.Name))),
			),
			h.Div(h.Class("mt-1 flex items-center gap-1 empty:hidden lg:flex-wrap"),
				g.If(system != "", h.Span(h.Class("me-1 text-xs text-muted-foreground"), g.Text(system))),
				g.If(hasExit(n.AdvertisedRoutes), badge("Exit Node", routesVariant([]string{"0.0.0.0/0", "::/0"}, n.EnabledRoutes))),
				g.If(len(routes) > 0, badge("Subnets", routesVariant(routes, n.EnabledRoutes))),
				g.If(d.SshEnabled != nil && *d.SshEnabled, badge("SSH", "outline")),
				g.If(d.BlocksIncomingConnections, badge("Shields Up", "outline")),
				g.If(n.Ephemeral, badge("Ephemeral", "outline")),
				g.If(get(n.Expiry).IsZero(), badge("Expiry Disabled", "outline")),
				g.If(len(n.Problems) > 0, badge("Error", "destructive")),
				g.If(n.UpdateAvailable, badge("Update", "info")),
			),
		),
		h.Td(h.Class("font-mono text-[13px]/5"), g.Map(n.Addresses, func(addr string) g.Node {
			return h.Div(h.Span(g.If(strings.Contains(addr, ":"), h.Class("text-muted-foreground")), g.Attr("data-copy"), g.Text(addr)))
		})),
		h.Td(h.Data("sort", ownerSort(n.Owner)), ownerLabel(n.Owner)),
		h.Td(h.Data("sort", stamp(get(n.LastSeen))), h.Span(h.Data("tooltip", "Last seen "+strings.ToLower(lastSeen)), state)),
	)
}

func Node(n *v0.Node, d *v2.Device, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		admin := a.AtLeast(auth.Admin)
		manage := a.AtLeast(auth.Member) && a.CanAccess(n.Owner.GetOrEmpty().User.GetOrEmpty().Id)
		approval := config(ctx).Node.DeviceApproval
		expiryValue, expiryLabel := "off", "Turn Off"
		if n.Expiry.IsNull() {
			expiryValue, expiryLabel = "on", "Turn On"
		}

		exitState := ""
		switch {
		case hasExit(n.EnabledRoutes):
			exitState = "Approved"
		case hasExit(n.AdvertisedRoutes):
			exitState = "Not Approved"
		}

		var settings g.Node
		switch {
		case manage:
			settings = g.Group{
				rows("",
					settingForm("Name", "Used for MagicDNS.", "/aio/nodes/"+n.Id+"/name", "Node renamed", "", nameInput("Name", n.Name)),
					g.If(admin, tagsSetting(n, tags)),
					g.If(admin, routesSetting(n)),
				),
				rows("",
					g.If(admin, exitRow(n)),
					g.If(admin, actionRow("Key Expiry", "Make the node log in again when its key expires.", nil,
						form("put", "/aio/nodes/"+n.Id+"/expiry", "Key expiry updated",
							button("outline", expiryLabel, h.Name("expiry"), h.Value(expiryValue)),
						),
					)),
					expiryRow(n, admin),
					g.If(!n.Approved || admin && approval, approvalRow(n, admin)),
				),
				danger("Delete Node", "Remove the node from your tailnet. This cannot be undone.", "Delete "+n.Name+"?", action{"Delete", "destructive", "delete", "/aio/nodes/" + n.Id, "Node deleted"}),
			}
		case admin && (!n.Approved || approval):
			settings = rows("", approvalRow(n, admin))
		}

		return layout(ctx, n.Name, "/aio/nodes",
			back("/aio/nodes", "Nodes"),
			heading(n.Name, n.Fqdn, g.If(admin && d.SshEnabled != nil && *d.SshEnabled, sshDialog(n))),
			h.Div(h.Class("grid gap-4"),
				details(
					detail("Status", "", statusDot(status(*n))),
					detail("Owner", "", ownerLabel(n.Owner)),
					detail("Addresses", "font-mono text-[13px]/5", g.Text(strings.Join(n.Addresses, ", "))),
					detail("Hostname", "", g.Text(n.Hostname)),
					detail("OS", "", g.Text(distro(n, d))),
					detail("Tailscale", "flex min-h-5 flex-wrap items-center gap-2 *:[text-box:trim-both_cap_alphabetic] [&_.btn]:[text-box:trim-both_cap_alphabetic]",
						h.Span(g.Text(n.ClientVersion)),
						g.If(n.UpdateAvailable, form("post", "/aio/nodes/"+n.Id+"/update", "Update started", h.Class("-my-0.5 flex"),
							button("outline", "Update", h.Data("size", "xs"), g.If(!manage, h.Disabled())),
						)),
					),
					g.Iff(d.ClientConnectivity != nil, func() g.Node {
						return g.Group{
							detail("Connectivity", "", g.Text(connectivity(d))),
							g.If(len(d.ClientConnectivity.Endpoints) > 0, detail("Endpoints", "font-mono text-[13px]/5", g.Text(strings.Join(d.ClientConnectivity.Endpoints, ", ")))),
						}
					}),
					g.If(joined(n) != "", detail("Joined With", "", g.Text(joined(n)))),
					g.If(exitState != "", detail("Exit Node", "", g.Text(exitState))),
					detail("Last Seen", "", g.Text(since(get(n.LastSeen)))),
					detail("Key Expires", "", g.Text(since(get(n.Expiry)))),
					detail("Created", "", g.Text(humanize.Time(n.Created))),
				),
				g.If(len(n.Problems) > 0, rows("", g.Map(n.Problems, func(code string) g.Node {
					p := problem(code)
					return actionRow(p[0], p[1], badge("Error", "destructive"))
				}))),
				settings,
			),
		)
	}
}

func sshDialog(n *v0.Node) g.Node {
	return g.Group{
		command("ssh", "show-modal", "outline", "SSH"),
		modal("ssh", "any",
			h.Form(h.Action("/aio/nodes/"+n.Id+"/ssh"), h.Target("_blank"), h.Data("turbo", "false"),
				h.Header(h.H2(g.Text("SSH to "+n.Name))),
				h.Section(h.Class("grid gap-4"),
					field("User", "ssh-user",
						h.Input(h.ID("ssh-user"), h.Class("input"), h.Name("user"), h.Value("root"), noAutofill, h.Required()),
					),
				),
				h.Footer(
					command("ssh", "close", "outline", "Cancel"),
					button("", "Connect"),
				),
			),
		),
		scoped(sshUserScript),
	}
}

func tagsSetting(n *v0.Node, tags []v0.Tag) g.Node {
	desc := "Tagged nodes are owned by their tags instead of a user."
	current := n.Owner.GetOrEmpty().Tags
	choices := tagChoices(tags, current)
	if len(choices) == 0 {
		return actionRow("Tags", desc, nil, h.A(h.Href("/aio/policy"), h.Class("btn"), h.Data("variant", "outline"), g.Text("Define Tags")))
	}

	confirm := ""
	if len(current) == 0 {
		confirm = "To undo this, sign in on the device again."
	}

	return settingForm("Tags", desc, "/aio/nodes/"+n.Id+"/tags", "Tags updated", confirm,
		h.Label(h.For("tags"), h.Class("sr-only"), g.Text("Tags")),
		combobox("tags", "tags", "none", true, choices, current),
	)
}

func routesSetting(n *v0.Node) g.Node {
	advertised := subnets(n.AdvertisedRoutes)
	listed := slices.Compact(slices.Sorted(slices.Values(slices.Concat(advertised, subnets(n.EnabledRoutes)))))
	if len(listed) == 0 {
		return nil
	}

	return settingForm("Routes", "Approve the subnet routes this node advertises.", "/aio/nodes/"+n.Id+"/routes", "Routes updated", "",
		h.Div(h.Class("grid flex-1 gap-3 max-sm:gap-0"),
			g.If(hasExit(n.EnabledRoutes), h.Input(h.Type("hidden"), h.Name("exit"), h.Value("on"))),
			g.Map(listed, func(r string) g.Node {
				class := "label font-mono text-[13px] max-sm:min-h-11"
				stale := !slices.Contains(advertised, r)
				if stale {
					class += " w-fit text-warning"
				}

				return h.Label(h.Class(class), g.If(stale, h.Data("tooltip", "Not Advertised")),
					h.Input(h.Type("checkbox"), h.Class("input"), h.Name("route"), h.Value(r), g.If(slices.Contains(n.EnabledRoutes, r), h.Checked())),
					g.Text(r),
				)
			}),
		),
	)
}

func exitRow(n *v0.Node) g.Node {
	routes := g.Map(subnets(n.EnabledRoutes), func(r string) g.Node { return h.Input(h.Type("hidden"), h.Name("route"), h.Value(r)) })
	if hasExit(n.EnabledRoutes) {
		return actionRow("Exit Node", "Other nodes can send all their traffic through this node.", nil,
			confirmButton("Revoke "+n.Name+" as Exit Node?", "Other nodes can’t use it as an exit node until it is approved again.", action{"Revoke", "outline", "put", "/aio/nodes/" + n.Id + "/routes", "Exit node revoked"}, routes),
		)
	}

	if !hasExit(n.AdvertisedRoutes) {
		return nil
	}

	return actionRow("Exit Node", "This node offers to route all traffic for other nodes.", nil,
		form("put", "/aio/nodes/"+n.Id+"/routes", "Exit node approved",
			routes,
			button("", "Approve", h.Name("exit"), h.Value("on")),
		),
	)
}

func expiryRow(n *v0.Node, admin bool) g.Node {
	if n.Expired {
		return actionRow("Node Key", "This node has to log in again before it can reach the tailnet.", badge("Expired", "destructive"),
			g.If(admin, form("put", "/aio/nodes/"+n.Id+"/expiry", "Node renewed",
				button("", "Renew", h.Name("expiry"), h.Value("on")),
			)),
		)
	}

	if n.Expiry.IsNull() {
		return nil
	}

	return actionRow("Expire Key", "The node has to log in again right away.", nil,
		confirmButton("Expire "+n.Name+"?", "It will have to log in again.", action{"Expire", "outline", "post", "/aio/nodes/" + n.Id + "/expire", "Node expired"}),
	)
}

func approvalRow(n *v0.Node, approve bool) g.Node {
	if n.Approved {
		return actionRow("Approval", "Unapproved nodes can’t reach the tailnet.", nil,
			confirmButton("Unapprove "+n.Name+"?", "It will lose access until it is approved again.", action{"Unapprove", "outline", "put", "/aio/nodes/" + n.Id + "/approval", "Node unapproved"}),
		)
	}

	return actionRow("Approval", "This node can’t reach the tailnet until it is approved.", nil,
		g.If(approve, form("put", "/aio/nodes/"+n.Id+"/approval", "Node approved",
			button("", "Approve", h.Name("approved"), h.Value("on")),
		)),
	)
}

func Keys(keys []v0.AuthKey, users []backend.User, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		admin := a.AtLeast(auth.Admin)
		tagOpts := tagChoices(tags, nil)

		var list g.Node
		switch {
		case len(keys) == 0 && a.AtLeast(auth.Member):
			list = empty("No Keys Yet", "Create a key to add devices without logging in on them.")
		case len(keys) == 0:
			list = empty("No Keys Yet", "Keys show up here once someone creates one.")
		default:
			list = g.Group{
				filters("key", len(keys), ownerFilter(keys, func(k v0.AuthKey) v0.UserOrTags { return k.Owner }),
					filter{"status", "Status", choices("valid", "used", "expired", "revoked"), false}),
				table([]string{"Key", "Description", "Owner", "Expires"}, g.Map(keys, keyRow)...),
			}
		}

		return layout(ctx, "Keys", "/aio/keys",
			heading("Keys", "",
				g.If(a.AtLeast(auth.Member), dialog("Create Key", "primary", "Create a Key", action{"Create Key", "", "post", "/aio/keys", ""}, nil,
					textField("Description", "description", ""),
					g.If(len(users) > 1, userSelect(a, users)),
					g.If(len(tagOpts) > 0 && admin, field("Tags (overrides user)", "tags", combobox("tags", "tags", "none", true, tagOpts, nil))),
					daysField("1"),
					h.Div(h.Class("grid gap-2"),
						toggle("reusable", "Reusable", "Can be used more than once."),
						toggle("ephemeral", "Ephemeral", "Devices are removed when they go offline."),
						g.If(config(ctx).Node.DeviceApproval && admin, toggle("preapproved", "Pre-approved", "Devices join without waiting for approval.")),
					),
				)),
			),
			list,
		)
	}
}

func keyRow(k v0.AuthKey) g.Node {
	return h.Tr(h.Data("owner", ownerKey(k.Owner)), h.Data("status", string(k.State)),
		h.Td(h.Data("sort", k.Prefix),
			h.A(h.Href("/aio/keys/"+k.Id), h.Class("sr-only"), g.Text(cmp.Or(k.Description, k.Prefix))),
			h.Span(h.Class("font-mono text-[13px]"), g.Attr("data-copy"), g.Text(k.Prefix)),
			h.Div(h.Class("mt-1 flex items-center gap-1 lg:flex-wrap"),
				h.Span(h.Class("me-1 text-xs text-muted-foreground"), g.Text(usage(k))),
				keyBadges(k),
			),
		),
		h.Td(h.Class("text-muted-foreground"), h.Data("sort", k.Description), g.Text(k.Description)),
		h.Td(h.Data("sort", ownerSort(k.Owner)), ownerLabel(k.Owner)),
		h.Td(h.Class("text-muted-foreground"), h.Data("sort", stamp(get(k.Expiry))), keyStatus(string(k.State), get(k.Expiry))),
	)
}

func Key(k *v0.AuthKey, nodes []v0.Node) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		title := cmp.Or(k.Description, k.Prefix)

		var list g.Node = empty("No Nodes", "Nodes that join with this key show up here.")
		if len(nodes) > 0 {
			list = table([]string{"Node", "Owner", "Last Seen"}, g.Map(nodes, func(n v0.Node) g.Node {
				return h.Tr(
					h.Td(h.Data("sort", n.Name),
						h.A(h.Href("/aio/nodes/"+n.Id), h.Class("sr-only"), g.Text(n.Name)),
						h.Span(h.Class("font-medium"), g.Attr("data-copy"), g.Text(n.Name)),
					),
					h.Td(ownerLabel(n.Owner)),
					h.Td(h.Class("text-muted-foreground"), h.Data("sort", stamp(get(n.LastSeen))), g.Text(since(get(n.LastSeen)))),
				)
			})...)
		}

		revoke := a.AtLeast(auth.Member) && a.CanAccess(k.Owner.GetOrEmpty().User.GetOrEmpty().Id) && k.State == v0.AuthKeyStateValid
		return layout(ctx, title, "/aio/keys",
			back("/aio/keys", "Keys"),
			heading(title, ""),
			h.Div(h.Class("grid gap-4"),
				details(
					detail("Status", "", keyStatus(string(k.State), get(k.Expiry))),
					detail("Owner", "", ownerLabel(k.Owner)),
					detail("Prefix", "font-mono text-[13px]/5", h.Span(g.Attr("data-copy"), g.Text(k.Prefix))),
					detail("Options", "flex flex-wrap items-center gap-1", h.Span(h.Class("me-1"), g.Text(usage(*k))), keyBadges(*k)),
					detail("Created", "", g.Text(since(get(k.Created)))),
					detail("First Used", "", g.Text(since(get(k.FirstUsed)))),
					g.If(!get(k.Revoked).IsZero(), detail("Revoked", "", g.Text(since(get(k.Revoked))))),
				),
				list,
				g.If(revoke, danger("Revoke Key", "It can’t be used to join anymore. Nodes that already joined are not affected. This cannot be undone.", "Revoke "+title+"?", action{"Revoke", "destructive", "delete", "/aio/keys/" + k.Id, "Key revoked"})),
			),
		)
	}
}

func keyBadges(k v0.AuthKey) g.Node {
	return g.Group{
		g.If(k.Ephemeral, badge("Ephemeral", "outline")),
		g.If(k.Preapproved, badge("Pre-approved", "outline")),
	}
}

func Users(users []backend.User) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		return layout(ctx, "Users", "/aio/users",
			heading("Users", "",
				g.If(a.AtLeast(auth.Admin), dialog("Add User", "primary", "Add a User", action{"Add User", "", "post", "/aio/users", ""}, nil,
					textField("Username", "name", ""),
					field("Role", "role", roleSelect("role", auth.Member)),
				)),
			),
			filters("user", len(users), filter{"role", "Role", choices("admin", "member", "viewer"), false}),
			table([]string{"Username", "Role", "Nodes", "Last Seen"}, g.Map(selfFirst(users, a.Id), func(u backend.User) g.Node {
				acc := u.Account
				return h.Tr(h.Data("role", string(acc.Role)),
					h.Td(h.Class("w-1/3"), h.Data("sort", u.Name),
						g.If(a.CanAccess(acc.Id), h.A(h.Href("/aio/users/"+u.Id), h.Class("sr-only"), g.Text(u.Name))),
						h.Span(h.Class("font-medium"), g.Attr("data-copy"), email(u.Name)),
					),
					h.Td(h.Class("capitalize"),
						g.Text(string(acc.Role)),
						g.If(u.Id == a.Id, h.Span(h.Class("text-muted-foreground normal-case"), g.Text(" (you)"))),
					),
					h.Td(g.Text(strconv.FormatInt(u.NodeCount, 10))),
					h.Td(h.Class("text-muted-foreground"), h.Data("sort", stamp(acc.LastSeen)), g.Text(since(acc.LastSeen))),
				)
			})...),
		)
	}
}

func User(u v0.User, acc auth.Account, apiKeys []v0.APIKey) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		manage := a.AtLeast(auth.Admin)
		return layout(ctx, u.Name, "/aio/users",
			back("/aio/users", "Users"),
			heading(u.Name, ""),
			h.Div(h.Class("grid gap-4"),
				g.If(manage, rows("",
					settingForm("Username", "Used in the policy as <username>@.", "/aio/users/"+u.Id+"/name", "User renamed", "", nameInput("Username", u.Name)),
					settingForm("Role", "Viewers only look, members manage their own nodes and keys, admins manage everything.", "/aio/users/"+u.Id+"/role", "Role updated", "", roleSelect("role", acc.Role)),
				)),
				g.If(a.CanAccess(u.Id), rows("",
					actionRow("Login Token", "Create a new token to log in with. Their current token stops working.", nil,
						confirmButton("Create a New Token for "+u.Name+"?", "Their current token stops working.", action{"New Token", "outline", "post", "/aio/users/" + u.Id + "/token", ""}),
					),
				)),
				g.If(manage && acc.AtLeast(auth.Admin), rows("",
					actionRow("API Keys", "Full access to headscale’s API, for scripts and tools.", nil,
						dialog("Create API Key", "outline", "Create an API Key", action{"Create API Key", "", "post", "/aio/users/" + u.Id + "/api-keys", ""}, nil, daysField("90")),
					),
					g.Map(apiKeys, apiKeyRow),
				)),
				g.If(manage, danger("Delete User", "Their nodes are deleted too. This cannot be undone.", "Delete "+u.Name+"?", action{"Delete", "destructive", "delete", "/aio/users/" + u.Id, "User deleted"})),
			),
		)
	}
}

func apiKeyRow(k v0.APIKey) g.Node {
	return h.Div(h.Class("flex flex-wrap items-center justify-between gap-4 px-5 py-3 max-sm:px-4"),
		h.Div(h.Class("grid gap-1 text-sm"),
			h.Span(h.Class("font-mono text-[13px]"), g.Text(k.Prefix)),
			h.Span(h.Class("flex flex-wrap gap-x-3 text-xs text-muted-foreground"),
				keyStatus(string(k.State), get(k.Expiry)),
				h.Span(g.Text("Last used "+strings.ToLower(since(get(k.LastSeen))))),
			),
		),
		g.If(k.State == v0.APIKeyStateValid, confirmButton("Revoke "+k.Prefix+"?", "Anything using it stops working.", action{"Revoke", "ghost", "delete", "/aio/api-keys/" + k.Id, "API key revoked"})),
	)
}

func Policy(data string) Page {
	return func(ctx context.Context) g.Node {
		return layout(ctx, "Policy", "/aio/policy", editor("Policy", "Save Policy", data, "Policy saved"))
	}
}

func Config(data string) Page {
	return func(ctx context.Context) g.Node {
		return layout(ctx, "Config", "/aio/config", editor("Config", "Save & Restart", data, ""))
	}
}

func Recovery(failure, config, policy string) Page {
	tabs := []string{"Config", "Error", "Policy"}
	return func(context.Context) g.Node {
		return page("Recovery", recoveryHeader(true),
			h.Form(h.Method("put"), h.Class("flex flex-1 flex-col"),
				heading("Recovery", "", button("", "Save & Restart")),
				h.Div(h.Class("group flex flex-1 flex-col overflow-hidden rounded-xl border-2 bg-card"),
					h.Div(h.Class("grid grid-cols-[1fr_auto_1fr] items-center border-b bg-muted/40 px-4 py-1 text-xs text-muted-foreground max-sm:px-3"),
						h.Span(
							h.Span(h.Class("hidden group-has-[[value=Error]:checked]:inline"), g.Text("Text")),
							h.Span(h.Class("hidden text-warning group-has-[:checked~[data-unsaved]:not([hidden])]:inline"), g.Text("Unsaved")),
							h.Span(h.Class("group-has-[[value=Error]:checked]:hidden group-has-[:checked~[data-unsaved]:not([hidden])]:hidden"), g.Text("HuJSON")),
						),
						h.Div(h.Class("flex gap-1"), g.Map(tabs, func(name string) g.Node {
							return h.Label(h.Class("cursor-pointer rounded-md px-2.5 py-1 max-[359px]:px-2 has-[[data-unsaved]:not([hidden])]:text-warning! hover:text-foreground has-checked:bg-accent has-checked:text-foreground has-focus-visible:ring-3 has-focus-visible:ring-foreground/25"),
								h.Input(h.Type("radio"), h.Class("sr-only"), h.Name("tab"), h.Value(name), h.AutoComplete("off"), g.If(name == "Error", h.Checked())),
								g.Text(name),
								h.Span(h.Class("sr-only"), h.Data("unsaved", strings.ToLower(name)), g.Attr("hidden"), g.Text("Unsaved")),
							)
						})),
						g.Map(tabs, func(name string) g.Node {
							return h.Div(h.Class("hidden justify-self-end max-sm:[&_span]:hidden group-has-[[value="+name+"]:checked]:block"), docsLink(name))
						}),
					),
					h.Div(h.Class("relative hidden min-h-80 flex-1 group-has-[[value=Error]:checked]:block"),
						h.Pre(h.Class("absolute inset-0 overflow-auto px-4 py-3 text-sm/5.5"), highlightError(failure)),
					),
					h.Div(h.Class("hidden flex-1 flex-col group-has-[[value=Config]:checked]:flex"), codeArea("config", config)),
					h.Div(h.Class("hidden flex-1 flex-col group-has-[[value=Policy]:checked]:flex"), codeArea("policy", policy)),
				),
			),
			scoped(editorScript),
		)
	}
}

func recoveryHeader(badge bool) g.Node {
	return h.Header(h.Class("border-b"),
		h.Div(h.Class("mx-auto flex h-14 max-w-7xl items-center px-4 sm:px-6"),
			h.Span(h.Class("font-semibold tracking-tight"), g.Text("headscale-aio")),
			h.Div(h.Class("ml-auto flex items-center gap-3"),
				g.If(badge, h.Span(h.Class("badge"), h.Data("variant", "destructive"), g.Text("Recovery"))),
				logout(),
			),
		),
	)
}

func Unavailable() Page {
	return func(context.Context) g.Node {
		return page("Unavailable", recoveryHeader(false),
			centered(
				card("headscale Is Down", "An admin needs to fix it.",
					h.A(h.Href("/aio/recovery"), h.Class("btn"), g.Text("Try Again")),
				),
			),
		)
	}
}

func editor(title, submit, data, msg string) g.Node {
	return g.Group{
		h.Form(h.Method("put"), h.Data("toast", msg), h.Class("flex flex-1 flex-col"),
			heading(title, "", button("", submit)),
			h.Div(h.Class("flex flex-1 flex-col overflow-hidden rounded-xl border-2 bg-card"),
				h.Div(h.Class("flex items-center justify-between border-b bg-muted/40 px-4 py-2 text-xs text-muted-foreground"),
					h.Span(h.Class("peer text-warning"), h.Data("unsaved", "data"), g.Attr("hidden"), g.Text("Unsaved")),
					h.Span(h.Class("hidden peer-[[hidden]]:inline"), g.Text("HuJSON")),
					docsLink(title),
				),
				codeArea("data", data),
			),
		),
		scoped(editorScript),
	}
}

func docsLink(name string) g.Node {
	return h.A(h.Href(docs[name].url), h.Target("_blank"), h.Rel("noreferrer"), h.Class("whitespace-nowrap hover:text-foreground"),
		h.Span(g.Text(docs[name].label)), g.Text(" Docs ↗"),
	)
}

func codeArea(name, data string) g.Node {
	return g.Group{
		h.Div(h.Class("editor min-h-80 flex-1")),
		h.Textarea(h.Name(name), g.Attr("hidden"), g.Text(data)),
	}
}

func SSH(n *v0.Node, user, key string) Page {
	return func(context.Context) g.Node {
		return page(user+"@"+n.Name, nil,
			stylesheet("https://cdn.jsdelivr.net/npm/@xterm/xterm@6.0.0/css/xterm.css", "sha384-n2n7twoohnW+d3myBKaUgl7DSiwidw6MkQy9oesGzkPpMjejKRR3XlnD+5yCdtBD"),
			script("https://cdn.jsdelivr.net/npm/@xterm/xterm@6.0.0/lib/xterm.js", "sha384-f/1U6Z9wM4D71a5eRXEZnyOTMOvjqxr2XLwh+Go1OvIl3L3tOcvUrzudnhbECwl4", false),
			script("https://cdn.jsdelivr.net/npm/@xterm/addon-fit@0.11.0/lib/addon-fit.js", "sha384-txoiwu4RR2GD3qySbaj+BbzibkLbSJRcfqGYMu6z1EqHil4A2dyBiBW5dlacG6OR", false),
			script("https://cdn.jsdelivr.net/npm/headscale-aio-ssh@0.0.1/wasm_exec.js", "sha384-PWCs+V4BDf9yY1yjkD/p+9xNEs4iEbuvq+HezAOJiY3XL5GI6VyJXMsvnjiwNbce", false),
			h.Div(h.Class("terminal fixed inset-3"), h.Data("key", key), h.Data("node", n.Id), h.Data("host", n.Addresses[0]), h.Data("user", user)),
			modal("check", "none",
				h.Form(h.Data("turbo", "false"),
					h.Header(
						h.H2(g.Text("Allow SSH?")),
						h.P(g.Text("Enter your token to confirm it's you.")),
					),
					h.Section(h.Class("grid gap-4"),
						h.Input(h.Class("input"), h.Type("password"), h.Name("token"), h.Aria("label", "Token"), h.AutoComplete("current-password"), h.SpellCheck("false"), h.Required()),
					),
					h.Footer(
						button("outline", "Reject", h.Type("button"), h.Name("reject")),
						button("", "Allow"),
					),
				),
			),
			h.Script(h.Type("module"), g.Raw(sshScript)),
		)
	}
}

func Restarting() Page {
	return func(context.Context) g.Node {
		return stream("update", g.Attr("targets", "body"),
			h.Div(h.ID("restarting"), h.Role("status"), h.Class("my-auto flex flex-col items-center text-center"),
				h.Span(h.Class("mb-4 size-6 rounded-full border-2 border-foreground/15 border-t-foreground motion-safe:animate-spin"), h.Aria("hidden", "true")),
				h.H1(h.Class("font-medium"), g.Text("Restarting headscale…")),
				h.P(h.Class("mt-1 text-sm text-muted-foreground"), g.Text("Saved. This page reloads when it is back.")),
			),
			scoped(restartScript),
		)
	}
}

func KeySecret(key string) Page {
	return func(ctx context.Context) g.Node {
		return secret(key, joinCommand(config(ctx).ServerURL, key, nil))
	}
}

func Secret(value string) Page {
	return func(context.Context) g.Node {
		return secret(value)
	}
}

func secret(value string, children ...g.Node) g.Node {
	return stream("append", g.Attr("targets", "body"),
		modal("secret", "none",
			h.Div(
				h.Header(
					h.H2(g.Text("Copy It Now")),
					h.P(g.Text("You won’t be able to see it again.")),
				),
				h.Section(h.Class("grid gap-4"), copyField(value), g.Group(children)),
				h.Footer(h.A(h.Href(""), h.Class("btn"), h.Data("turbo-action", "replace"), g.Attr("data-done"), g.Text("Done"))),
				h.Script(g.Raw("document.getElementById('secret').showModal()")),
			),
		),
	)
}

func Error(msg string) Page {
	return func(ctx context.Context) g.Node {
		return layout(ctx, "Error", "",
			centered(
				card("Something Went Wrong", msg,
					h.A(h.Href("/aio/nodes"), h.Class("btn"), g.Text("Back to Nodes")),
				),
			),
		)
	}
}

func Pending(p PendingItems) Page {
	return func(ctx context.Context) g.Node {
		total := len(p.Users) + len(p.Unsupported) + len(p.Orphans) + len(p.JoinKeys) + len(p.APIKeys)
		var list g.Node = empty("Nothing Pending", "Nothing needs fixing. Yet...")
		if total > 0 {
			list = g.Group{
				filters("item", total, filter{"type", "Type", []choice{{"unassigned", "Unassigned"}, {"orphaned", "Orphaned"}, {"unsupported", "Unsupported"}, {"join-key", "Join Key"}, {"api-key", "API Key"}}, false}),
				table([]string{"Name", "Type", "Problem", ""},
					g.Map(p.Users, unassignedRow),
					g.Map(p.Unsupported, unsupportedRow),
					g.Map(p.Orphans, orphanRow),
					g.Map(p.JoinKeys, joinKeyRow),
					g.Map(p.APIKeys, func(k v0.APIKey) g.Node { return pendingAPIKeyRow(k, p.Accounts) }),
				),
			}
		}

		return layout(ctx, "Pending", "/aio/pending", heading("Pending", ""), list)
	}
}

func unassignedRow(u v0.User) g.Node {
	name := cmp.Or(u.Name, u.LoginName)
	return pendingRow(name, "unassigned", "Unassigned", "Headscale user without a role. "+count(int(u.NodeCount), "node")+".",
		dialog("Remediate", "outline", "Assign a Role to "+name, action{"Assign Role", "", "post", "/aio/pending/users/" + u.Id, ""}, &action{"Delete User", "destructive", "delete", "/aio/users/" + u.Id, "User deleted"},
			field("Role", "role-"+u.Id, roleSelect("role-"+u.Id, auth.Member)),
			h.P(h.Class("text-sm text-muted-foreground"), g.Text("Deleting removes their nodes too. This cannot be undone.")),
		),
	)
}

func unsupportedRow(u v0.User) g.Node {
	name := cmp.Or(u.Name, u.LoginName)
	clear := action{"Clear Profile", "", "post", "/aio/pending/users/" + u.Id, "Profile cleared"}
	del := action{"Delete User", "destructive", "delete", "/aio/users/" + u.Id, "User deleted"}

	fix := dialog("Remediate", "outline", "Delete "+name+"?", del, nil, g.Text("Only deleting removes the OIDC link. Their nodes are deleted too. This cannot be undone."))
	switch {
	case u.Provider == v0.UserProviderLocal:
		fix = dialog("Remediate", "outline", "Clear "+name+"’s Profile?", clear, nil, g.Text("Removes the email, display name and profile picture."))
	case u.Email != "" || u.DisplayName != "" || u.ProfilePicUrl != "":
		fix = dialog("Remediate", "outline", "Clear "+name+"’s Profile?", clear, &del, g.Text("Clearing removes the email, display name and profile picture. Only deleting removes the OIDC link, along with their nodes. This cannot be undone."))
	}

	return pendingRow(name, "unsupported", "Unsupported", unsupportedFields(u), fix)
}

func orphanRow(a auth.Account) g.Node {
	name := "User #" + a.Id
	return pendingRow(name, "orphaned", "Orphaned", capitalize(string(a.Role))+" account without a headscale user.",
		dialog("Remediate", "outline", "Recreate "+name+"?", action{"Recreate", "", "post", "/aio/pending/users/" + a.Id, "User recreated"}, &action{"Delete Account", "destructive", "delete", "/aio/users/" + a.Id, "Account deleted"},
			h.P(h.Class("text-sm text-muted-foreground"), g.Text("Recreating keeps the account’s role and token. Deleting makes its token stop working.")),
			field("Username", "search-name-"+a.Id,
				h.Input(h.ID("search-name-"+a.Id), h.Class("input"), h.Type("text"), h.Name("name"), noAutofill),
			),
		),
	)
}

func joinKeyRow(k v0.AuthKey) g.Node {
	owner := k.Owner.GetOrEmpty().User.GetOrEmpty()
	return pendingRow(k.Prefix, "join-key", "Join Key", "Owned by “"+owner.LoginName+"”, who has no role. Anyone with it can join devices as them.",
		dialog("Remediate", "outline", "Fix "+k.Prefix+"?", action{"Revoke", "destructive", "delete", "/aio/keys/" + k.Id, "Join key revoked"}, &action{"Assign Role", "outline", "post", "/aio/pending/users/" + owner.Id, ""},
			field("Role for "+owner.LoginName, "key-role-"+k.Id, roleSelect("key-role-"+k.Id, auth.Member)),
			h.P(h.Class("text-sm text-muted-foreground"), g.Text("Revoke the key, or assign its owner a role to keep it.")),
		),
	)
}

func pendingAPIKeyRow(k v0.APIKey, accounts map[string]auth.Account) g.Node {
	owner := k.Owner.GetOrEmpty().User.GetOrEmpty()
	who := "Has no owner."
	if owner.Id != "" {
		who = "Owned by “" + owner.Name + "” (" + capitalize(cmp.Or(string(accounts[owner.Id].Role), "no role")) + ")."
	}

	return pendingRow(k.Prefix, "api-key", "API Key", who+" Only admins should have API keys.",
		dialog("Remediate", "outline", "Revoke "+k.Prefix+"?", action{"Revoke", "destructive", "delete", "/aio/api-keys/" + k.Id, "API key revoked"}, nil, g.Text("Anything using it stops working.")),
	)
}

func pendingRow(name, typ, label, problem string, fix g.Node) g.Node {
	var nameCell g.Node = h.Span(h.Class("font-medium"), g.Text(name))
	if strings.HasSuffix(typ, "key") {
		nameCell = h.Span(h.Class("font-mono text-[13px]"), g.Attr("data-copy"), g.Text(name))
	}

	return h.Tr(h.Data("type", typ),
		h.Td(h.Data("sort", name), nameCell),
		h.Td(g.Text(label)),
		h.Td(h.Class("text-muted-foreground"), g.Text(problem)),
		h.Td(h.Div(h.Class("flex justify-end"), fix)),
	)
}

const sshUserScript = `
const f = document.querySelector('#ssh form');
const key = 'ssh-user:' + f.getAttribute('action');
f.user.value = localStorage.getItem(key) ?? localStorage.getItem('ssh-user') ?? f.user.value;
f.addEventListener('submit', () => {
	f.closest('dialog').close();
	localStorage.setItem(key, f.user.value);
	localStorage.setItem('ssh-user', f.user.value);
});
`

const restartScript = `
const poll = () => document.getElementById('restarting') && fetch('/aio/login').then(r => r.ok ? location.assign('/aio/config') : setTimeout(poll, 1000), () => setTimeout(poll, 1000));
setTimeout(poll, 2000);
`

const editorScript = `
const init = () => document.querySelectorAll('.editor').forEach(el => {
	const area = el.nextElementSibling;
	const editor = ace.edit(el, {
		tabSize: 2,
		value: area.value,
		mode: 'ace/mode/json5',
		theme: { cssClass: 'ace-basecoat', cssText: '', isDark: true },
		fontFamily: '"Geist Mono Variable", ui-monospace, SFMono-Regular, Menlo, monospace',
		fontSize: 14,
		highlightActiveLine: false,
		showPrintMargin: false,
		wrap: false,
	});
	editor.renderer.setPadding(12);
	editor.renderer.setScrollMargin(8, 8);
	area.form.addEventListener('submit', () => { area.value = editor.getValue() });
	const saved = editor.getValue();
	el.changed = () => editor.getValue() !== saved;
	editor.on('change', () => { area.form.querySelector('[data-unsaved=' + area.name + ']').hidden = !el.changed?.() });
	editor.commands.removeCommands(['gotoline', 'openCommandPallete', 'openCommandPalette', 'modeSelect', 'goToNextError', 'goToPreviousError', 'showSettingsMenu']);
	let selected = [];
	const mark = () => {
		selected.forEach(row => editor.session.removeGutterDecoration(row, 'ace_gutter-selected'));
		const { start, end } = editor.getSelectionRange();
		selected = Array.from({ length: end.row - start.row + 1 }, (_, i) => start.row + i);
		selected.forEach(row => editor.session.addGutterDecoration(row, 'ace_gutter-selected'));
	};
	editor.selection.on('changeCursor', mark);
	editor.selection.on('changeSelection', mark);
	mark();
	editor.renderer.updateFull(true);
});
window.ace ? init() : addEventListener('DOMContentLoaded', init);
`

const sshScript = `
const el = document.querySelector('.terminal');
const dialog = document.getElementById('check');
const check = dialog.querySelector('form');
const term = new Terminal({ fontFamily: '"Geist Mono Variable", ui-monospace, monospace', fontSize: 14, allowTransparency: true, theme: { background: '#0000' } });
const fit = new FitAddon.FitAddon();
const line = text => term.write('\r\x1b[2K' + text);
let session, checkID;

const connect = () => {
	term.reset();
	line('Connecting...');
	let started = false;
	session = startSSH({
		host: el.dataset.host,
		user: el.dataset.user,
		rows: term.rows,
		cols: term.cols,
		write: data => {
			if (!started) line('');
			started = true;
			term.write(data);
		},
		banner: async msg => {
			const id = msg.match(/\/auth\/([A-Za-z0-9-]+)/)?.[1];
			const doc = id && new DOMParser().parseFromString(await fetch('/aio/ssh-check/' + id).then(r => r.text()), 'text/html');
			if (doc?.querySelector('[data-destination]')?.dataset.destination !== el.dataset.node) return line(id ? 'Blocked an SSH check: wrong node, expired or logged out.' : msg.replaceAll('\n', '\r\n'));
			checkID = id;
			dialog.querySelector('h2').textContent = doc.querySelector('.card h1').textContent;
			dialog.showModal();
		},
		done: err => {
			session = null;
			dialog.close();
			term.write('\r\n' + (err || 'Disconnected.') + ' Press Enter to reconnect.\r\n');
		},
	});
};

const answer = async method => {
	const r = await fetch('/aio/ssh-check/' + checkID, { method, body: method === 'POST' ? new URLSearchParams(new FormData(check)) : null });
	const msg = !r.ok && new DOMParser().parseFromString(await r.text(), 'text/html').querySelector('.card p')?.textContent;
	if (msg) return check.token.setCustomValidity(msg), check.token.reportValidity();
	dialog.close();
	check.reset();
	term.focus();
};
check.onsubmit = e => { e.preventDefault(); answer('POST'); };
check.reject.onclick = () => answer('DELETE');
check.token.oninput = () => check.token.setCustomValidity('');

term.loadAddon(fit);
term.open(el);
term.focus();
document.fonts.ready.then(() => fit.fit());
new ResizeObserver(() => fit.fit()).observe(el);
term.onResize(({ rows, cols }) => session?.resize(rows, cols));

line('Starting...');
const dir = { mode: 0o40700, dev: 0, ino: 0, nlink: 1, uid: 0, gid: 0, rdev: 0, size: 0, blksize: 0, blocks: 0, atimeMs: 0, mtimeMs: 0, ctimeMs: 0 };
Object.assign(fs, { mkdir: (path, perm, cb) => cb(null), stat: (path, cb) => cb(null, dir) });
const go = new Go();
WebAssembly.instantiateStreaming(fetch('https://cdn.jsdelivr.net/npm/headscale-aio-ssh@0.0.1/ssh.wasm', { integrity: 'sha384-6gsyccR71tn7CX99jrLJrcZAb24AqZTe4K2gfCjTNHEVTFXOgVfb+IWU1wzPQgn6' }), go.importObject)
	.then(({ instance }) => {
		go.run(instance);
		return startNode(el.dataset.key);
	})
	.then(() => {
		term.onData(d => session ? session.input(d) : d === '\r' && connect());
		connect();
	}, err => line(String(err)));
`
