package ui

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/dustin/go-humanize"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func Login() Page {
	return layout("Log In", "", centered(
		wordmark(),
		formCard("Log In", "Use the token you were given.", "",
			tokenField("Token", "current-password"),
			button("", "Log In"),
		),
	))
}

func Setup() Page {
	return layout("Set Up", "", centered(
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
	))
}

func Register(req *v0.AuthRequest, users []backend.User) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		desc := "It will join your tailnet."
		if config(ctx).Node.DeviceApproval {
			desc = "It will join your tailnet once an admin approves it."
		}

		return layout("Add Device", "/aio/nodes",
			centered(formCard("Add "+req.Hostname+"?", desc, "Device added",
				g.If(len(users) > 1, userSelect("user", "User", a.Id, a, users)),
				decide("Add Device"),
			)),
			form("delete", "/aio/register/"+req.Id, "Request rejected", h.ID("reject")),
		)(ctx)
	}
}

func SSHCheck(req *v0.AuthRequest) Page {
	src, dst := req.Source.GetOrEmpty(), req.Destination.GetOrEmpty()
	return layout("Allow SSH", "/aio/nodes",
		centered(formCard("Allow SSH? ("+src.Name+" → "+dst.Name+")", "Enter your token to confirm it’s you.", "SSH allowed",
			tokenField("Token", "current-password"),
			decide("Allow"),
		)),
		form("delete", "/aio/ssh-check/"+req.Id, "Request rejected", h.ID("reject"), h.Data("destination", dst.Id)),
	)
}

func Nodes(nodes []backend.Node, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		var owners []v0.UserOrTags
		for _, n := range nodes {
			owners = append(owners, n.Owner)
		}

		return layout("Nodes", "/aio/nodes",
			heading("Nodes", "",
				locked(!auth.CurrentAccount(ctx).AtLeast(auth.Member),
					command("add-node", "show-modal", "", "Add Node"),
					modal("add-node", "any", h.Div(
						h.Header(
							h.H2(g.Text("Add a Node")),
							h.P(g.Text("Run this on the device, then open the link it prints.")),
						),
						h.Section(joinCommand(config(ctx).ServerURL, "", tags)),
						h.Footer(h.Class("sm:justify-between"),
							h.A(h.Href("/aio/keys"), h.Class("btn"), h.Data("variant", "outline"), g.Text("Keys")),
							command("add-node", "close", "outline", "Close"),
						),
					)),
				),
			),
			filters("node", len(nodes),
				ownerFilter(owners),
				filter{"Route", []choice{{"exit", "Exit Node"}, {"subnets", "Subnets"}}},
				filter{"Status", choices(nodeStatuses...)},
			),
			nodeTable(empty("No Nodes Yet", "Nodes show up here once a device joins your tailnet."), g.Map(nodes, nodeRow)),
		)(ctx)
	}
}

func nodeTable(placeholder g.Node, body g.Group) g.Node {
	return table([]string{"Name", "Addresses", "Owner", "Status"}, "Status", placeholder, body)
}

func nodeRow(n backend.Node) g.Node {
	s := status(n)
	order := strconv.Itoa(slices.Index(nodeStatuses, s))
	lastSeen := since(get(n.LastSeen))
	system, routes := distro(n), subnets(n.AdvertisedRoutes)
	var state g.Node = statusDot(s)
	if s == "offline" {
		state = h.Span(h.Class("inline-flex items-center gap-2 text-muted-foreground"), dot(s), g.Text(lastSeen))
		order += " " + strconv.Itoa(int(time.Since(get(n.LastSeen)).Seconds()))
	}

	return h.Tr(h.Data("owner", ownerKey(n.Owner)), h.Data("status", s), h.Data("route", join(" ", option{"exit", hasExit(n.AdvertisedRoutes)}, option{"subnets", len(routes) > 0})),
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
				g.If(n.SSH, badge("SSH", "outline")),
				g.If(n.ShieldsUp, badge("Shields Up", "outline")),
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
		h.Td(h.Data("sort", order), h.Span(h.Data("tooltip", "Last seen "+strings.ToLower(lastSeen)), state)),
	)
}

func Node(n backend.Node, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		admin := a.AtLeast(auth.Admin)
		manage := a.AtLeast(auth.Member) && a.CanAccess(n.Owner.GetOrEmpty().User.GetOrEmpty().Id)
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

		return layout(n.Name, "/aio/nodes",
			back("/aio/nodes", "Nodes"),
			heading(n.Name, n.Fqdn, g.If(admin && n.SSH, sshDialog(n))),
			h.Div(h.Class("grid gap-4"),
				details(
					detail("Status", "", statusDot(status(n))),
					detail("Owner", "", ownerLabel(n.Owner)),
					detail("Addresses", "font-mono text-[13px]/5", g.Text(strings.Join(n.Addresses, ", "))),
					detail("Hostname", "", g.Text(n.Hostname)),
					detail("OS", "", g.Text(distro(n))),
					detail("Tailscale", "flex min-h-5 flex-wrap items-center gap-2 *:[text-box:trim-both_cap_alphabetic] [&_.btn]:[text-box:trim-both_cap_alphabetic]",
						h.Span(g.Text(n.ClientVersion)),
						g.If(n.UpdateAvailable, locked(!manage, form("post", "/aio/nodes/"+n.Id+"/update", "Update started", h.Class("-my-0.5 flex"),
							button("outline", "Update", h.Data("size", "xs")),
						))),
					),
					g.Iff(n.Connectivity != nil, func() g.Node {
						return g.Group{
							detail("Connectivity", "", g.Text(connectivity(n))),
							g.If(len(n.Connectivity.Endpoints) > 0, detail("Endpoints", "font-mono text-[13px]/5", g.Text(strings.Join(n.Connectivity.Endpoints, ", ")))),
						}
					}),
					g.If(joined(n) != "", detail("Joined With", "", g.Text(joined(n)))),
					g.If(exitState != "", detail("Exit Node", "", g.Text(exitState))),
					detail("Last Seen", "", g.Text(since(get(n.LastSeen)))),
					detail("Key Expires", "", g.Text(since(get(n.Expiry)))),
					detail("Created", "", g.Text(humanize.Time(n.Created))),
				),
				g.If(len(n.Problems) > 0, rows(g.Map(n.Problems, problemRow))),
				rows(
					locked(!manage, settingForm("Name", "Used for MagicDNS.", "/aio/nodes/"+n.Id+"/name", "Node renamed", "", nameInput("Name", n.Name))),
					locked(!admin, tagsSetting(n, tags, admin), routesSetting(n)),
				),
				rows(
					g.If(!n.Approved || config(ctx).Node.DeviceApproval, locked(!admin, approvalRow(n))),
					locked(!admin,
						exitRow(n),
						actionRow("Key Expiry", "Make the node log in again when its key expires.", nil,
							form("put", "/aio/nodes/"+n.Id+"/expiry", "Key expiry updated",
								button("outline", expiryLabel, h.Name("expiry"), h.Value(expiryValue)),
							),
						),
					),
					g.If(n.Expired || !n.Expiry.IsNull(), locked(!manage || n.Expired && !admin, expiryRow(n))),
				),
				locked(!manage, danger("Delete Node", "Remove the node from your tailnet. This cannot be undone.", "Delete "+n.Name+"?", action{"Delete", "destructive", "delete", "/aio/nodes/" + n.Id, "Node deleted"})),
			),
		)(ctx)
	}
}

func sshDialog(n backend.Node) g.Node {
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

func tagsSetting(n backend.Node, tags []v0.Tag, admin bool) g.Node {
	desc := "Tagged nodes are owned by their tags instead of a user."
	current := n.Owner.GetOrEmpty().Tags
	choices := tagChoices(tags, current)
	if len(choices) == 0 && admin {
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

func routesSetting(n backend.Node) g.Node {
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

func exitRow(n backend.Node) g.Node {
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

func expiryRow(n backend.Node) g.Node {
	if n.Expired {
		return actionRow("Node Key", "This node has to log in again before it can reach the tailnet.", badge("Expired", "destructive"),
			form("put", "/aio/nodes/"+n.Id+"/expiry", "Node renewed",
				button("", "Renew", h.Name("expiry"), h.Value("on")),
			),
		)
	}

	return actionRow("Expire Key", "The node has to log in again right away.", nil,
		confirmButton("Expire "+n.Name+"?", "It will have to log in again.", action{"Expire", "outline", "post", "/aio/nodes/" + n.Id + "/expire", "Node expired"}),
	)
}

func approvalRow(n backend.Node) g.Node {
	if n.Approved {
		return actionRow("Approval", "Unapproved nodes can’t reach the tailnet.", nil,
			confirmButton("Unapprove "+n.Name+"?", "It will lose access until it is approved again.", action{"Unapprove", "outline", "put", "/aio/nodes/" + n.Id + "/approval", "Node unapproved"}),
		)
	}

	return actionRow("Approval", "This node can’t reach the tailnet until it is approved.", nil,
		form("put", "/aio/nodes/"+n.Id+"/approval", "Node approved",
			button("", "Approve", h.Name("approved"), h.Value("on")),
		),
	)
}

func Keys(keys []v0.AuthKey, apiKeys []v0.APIKey, users []backend.User, tags []v0.Tag) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		admin := a.AtLeast(auth.Admin)
		tagOpts := tagChoices(tags, nil)
		hint := "Keys show up here once someone creates one."
		if a.AtLeast(auth.Member) {
			hint = "Create a key to add devices without logging in on them."
		}

		types := []choice{{"single-use", "Single Use"}, {"reusable", "Reusable"}}
		if admin {
			types = append(types, choice{"api", "API Key"})
		}

		var body g.Group
		var owners []v0.UserOrTags
		for _, k := range keys {
			body = append(body, keyRow(k))
			owners = append(owners, k.Owner)
		}

		for _, k := range apiKeys {
			body = append(body, apiKeyRow(k))
			owners = append(owners, k.Owner)
		}

		return layout("Keys", "/aio/keys",
			heading("Keys", "",
				locked(!a.AtLeast(auth.Member),
					command("/aio/keys", "show-modal", "primary", "Create Key"),
					formModal("Create a Key", action{"Create Key", "", "post", "/aio/keys", ""},
						g.If(admin, h.Div(h.Class("grid sm:me-auto"), g.Attr("onclick", "this.closest('dialog').close()"), command("/aio/api-keys", "show-modal", "outline", "Create API Key"))),
						textField("Description", "description", ""),
						g.If(len(users) > 1, userSelect("user", "User", a.Id, a, users)),
						g.If(len(tagOpts) > 0 || !admin, locked(!admin, field("Tags (overrides user)", "tags", combobox("tags", "tags", "none", true, tagOpts, nil)))),
						daysField("days", "1"),
						h.Div(h.Class("grid gap-2"),
							toggle("reusable", "Reusable", "Can be used more than once."),
							toggle("ephemeral", "Ephemeral", "Nodes are removed when they go offline."),
							g.If(config(ctx).Node.DeviceApproval, locked(!admin, toggle("preapproved", "Pre-approved", "Devices join without waiting for approval."))),
						),
					),
				),
				g.If(admin, formModal("Create an API Key", action{"Create API Key", "", "post", "/aio/api-keys", ""}, nil,
					h.P(h.Class("text-sm text-muted-foreground"), g.Text("Has full access to headscale’s API, whoever owns it. Deleting the owner deletes the key too.")),
					userSelect("owner", "Owner", "", a, users),
					daysField("api-days", "90"),
				)),
			),
			filters("key", len(owners),
				filter{"Type", types},
				ownerFilter(owners),
				filter{"Status", choices("valid", "used", "expired", "revoked")},
			),
			keyTable(empty("No Keys Yet", hint), body),
		)(ctx)
	}
}

func keyTable(placeholder g.Node, body g.Group) g.Node {
	return table([]string{"Key", "Description", "Owner", "Expires"}, "Expires", placeholder, body)
}

func keyRow(k v0.AuthKey) g.Node {
	return h.Tr(h.Data("type", keyType(k).Value), h.Data("owner", ownerKey(k.Owner)), h.Data("status", string(k.State)),
		h.Td(h.Data("sort", k.Prefix),
			h.A(h.Href("/aio/keys/"+k.Id), h.Class("sr-only"), g.Text(cmp.Or(k.Description, k.Prefix))),
			h.Span(h.Class("font-mono text-[13px]"), g.Attr("data-copy"), g.Text(k.Prefix)),
			h.Div(h.Class("mt-1 flex items-center gap-1 lg:flex-wrap"),
				h.Span(h.Class("me-1 text-xs text-muted-foreground"), g.Text(keyType(k).Label)),
				keyBadges(k),
			),
		),
		h.Td(h.Class("text-muted-foreground"), h.Data("sort", k.Description), g.Text(k.Description)),
		h.Td(h.Data("sort", ownerSort(k.Owner)), ownerLabel(k.Owner)),
		expiryCell(string(k.State), get(k.Expiry)),
	)
}

func apiKeyRow(k v0.APIKey) g.Node {
	return h.Tr(h.Data("type", "api"), h.Data("owner", ownerKey(k.Owner)), h.Data("status", string(k.State)),
		h.Td(h.Data("sort", k.Prefix),
			h.A(h.Href("/aio/api-keys/"+k.Id), h.Class("sr-only"), g.Text(k.Prefix)),
			h.Span(h.Class("font-mono text-[13px]"), g.Attr("data-copy"), g.Text(k.Prefix)),
			h.Div(h.Class("mt-1 text-xs text-muted-foreground"), g.Text("API Key")),
		),
		h.Td(),
		h.Td(h.Data("sort", ownerSort(k.Owner)), ownerLabel(k.Owner)),
		expiryCell(string(k.State), get(k.Expiry)),
	)
}

func expiryCell(state string, expiry time.Time) g.Node {
	order := "0 "
	if state != "valid" {
		order = "1 "
	}

	return h.Td(h.Class("text-muted-foreground"), h.Data("sort", order+stamp(expiry)), keyStatus(state, expiry))
}

func Key(k *v0.AuthKey, nodes []backend.Node) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		title := cmp.Or(k.Description, k.Prefix)
		manage := a.AtLeast(auth.Member) && a.CanAccess(k.Owner.GetOrEmpty().User.GetOrEmpty().Id)

		var nodeRows g.Group
		for _, n := range nodes {
			if n.AuthKeyId.GetOrEmpty() == k.Id {
				nodeRows = append(nodeRows, nodeRow(n))
			}
		}

		return layout(title, "/aio/keys",
			back("/aio/keys", "Keys"),
			heading(title, ""),
			h.Div(h.Class("grid gap-4"),
				details(
					detail("Status", "", keyStatus(string(k.State), get(k.Expiry))),
					detail("Owner", "", ownerLabel(k.Owner)),
					detail("Prefix", "font-mono text-[13px]/5", h.Span(g.Attr("data-copy"), g.Text(k.Prefix))),
					detail("Type", "flex flex-wrap items-center gap-1", h.Span(h.Class("me-1"), g.Text(keyType(*k).Label)), keyBadges(*k)),
					detail("Created", "", g.Text(since(get(k.Created)))),
					detail("First Used", "", g.Text(since(get(k.FirstUsed)))),
					g.If(!get(k.Revoked).IsZero(), detail("Revoked", "", g.Text(since(get(k.Revoked))))),
				),
				section("Nodes", nodeTable(nil, nodeRows)),
				g.If(k.State == v0.AuthKeyStateValid, locked(!manage, danger("Revoke Key", "It can’t be used to join anymore. Nodes that already joined are not affected. This cannot be undone.", "Revoke "+title+"?", action{"Revoke", "destructive", "delete", "/aio/keys/" + k.Id, "Key revoked"}))),
			),
		)(ctx)
	}
}

func keyBadges(k v0.AuthKey) g.Node {
	return g.Group{
		g.If(k.Ephemeral, badge("Ephemeral", "outline")),
		g.If(k.Preapproved, badge("Pre-approved", "outline")),
	}
}

func APIKey(k *v0.APIKey) Page {
	return layout(k.Prefix, "/aio/keys",
		back("/aio/keys", "Keys"),
		heading(k.Prefix, ""),
		h.Div(h.Class("grid gap-4"),
			details(
				detail("Status", "", keyStatus(string(k.State), get(k.Expiry))),
				g.If(ownerKey(k.Owner) != "", detail("Owner", "", ownerLabel(k.Owner))),
				detail("Type", "", g.Text("API Key")),
				detail("Created", "", g.Text(since(get(k.Created)))),
				detail("Last Used", "", g.Text(since(get(k.LastSeen)))),
				g.If(!get(k.Revoked).IsZero(), detail("Revoked", "", g.Text(since(get(k.Revoked))))),
			),
			g.If(k.State == v0.APIKeyStateValid, danger("Revoke Key", "Anything using it stops working. This cannot be undone.", "Revoke "+k.Prefix+"?", action{"Revoke", "destructive", "delete", "/aio/api-keys/" + k.Id, "Key revoked"})),
		),
	)
}

func Users(users []backend.User) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		return layout("Users", "/aio/users",
			heading("Users", "",
				locked(!a.AtLeast(auth.Admin), dialog("Add User", "primary", "Add a User", action{"Add User", "", "post", "/aio/users", ""},
					textField("Username", "name", ""),
					field("Role", "role", roleSelect("role", auth.Member)),
				)),
			),
			filters("user", len(users), filter{"Role", choices("viewer", "member", "admin")}),
			table([]string{"Username", "Role", "Nodes", "Last Seen"}, "Username", nil, g.Map(users, func(u backend.User) g.Node {
				acc := u.Account
				return h.Tr(h.Data("role", string(acc.Role)),
					h.Td(h.Class("w-1/3"), h.Data("sort", userName(u)),
						h.A(h.Href("/aio/users/"+u.Id), h.Class("sr-only"), g.Text(userName(u))),
						h.Span(h.Class("font-medium"), g.Attr("data-copy"), email(userName(u))),
						g.If(userProblems(u) != "", badge("Warning", "warning")),
					),
					h.Td(h.Class("capitalize"),
						g.Text(cmp.Or(string(acc.Role), "none")),
						g.If(u.Id == a.Id, h.Span(h.Class("text-muted-foreground normal-case"), g.Text(" (you)"))),
					),
					h.Td(g.Text(strconv.FormatInt(u.NodeCount, 10))),
					h.Td(h.Class("text-muted-foreground"), h.Data("sort", stamp(acc.LastSeen)), g.Text(since(acc.LastSeen))),
				)
			})),
		)(ctx)
	}
}

func User(u backend.User, nodes []backend.Node, keys []v0.AuthKey, apiKeys []v0.APIKey) Page {
	return func(ctx context.Context) g.Node {
		a := auth.CurrentAccount(ctx)
		manage := a.AtLeast(auth.Admin)
		name, url := userName(u), "/aio/users/"+u.Id
		local := u.Provider == v0.UserProviderLocal
		whose := "Their"
		if u.Id == a.Id {
			whose = "Your"
		}

		var nodeRows, keyRows g.Group
		for _, n := range nodes {
			if ownerKey(n.Owner) == u.Id {
				nodeRows = append(nodeRows, nodeRow(n))
			}
		}

		for _, k := range keys {
			if ownerKey(k.Owner) == u.Id && k.State == v0.AuthKeyStateValid {
				keyRows = append(keyRows, keyRow(k))
			}
		}

		for _, k := range apiKeys {
			if ownerKey(k.Owner) == u.Id && k.State == v0.APIKeyStateValid {
				keyRows = append(keyRows, apiKeyRow(k))
			}
		}

		return layout(name, "/aio/users",
			back("/aio/users", "Users"),
			heading(name, ""),
			h.Div(h.Class("grid gap-4"),
				rows(
					g.If(local, locked(!manage, settingForm("Username", "Used in the policy as <username>@.", url+"/name", "User renamed", "", nameInput("Username", u.Name)))),
					g.If(u.Account.Id != "", locked(!manage, settingForm("Role", "Viewers only look, members manage their own nodes and keys, admins manage everything.", url+"/role", "Role updated", "", roleSelect("role", u.Role)))),
					g.If(u.AtLeast(auth.Viewer), locked(!a.CanAccess(u.Id),
						actionRow("Login Token", "Create a new token to log in with. "+whose+" current token stops working.", nil,
							confirmButton("Create a New Token for "+name+"?", whose+" current token stops working.", action{"New Token", "outline", "post", url + "/token", ""}),
						),
					)),
				),
				g.If(userProblems(u) != "", locked(!manage, rows(repairRow(u)))),
				section("Nodes", nodeTable(nil, nodeRows)),
				section("Valid Keys", keyTable(nil, keyRows)),
				locked(!manage, danger("Delete User", whose+" nodes and keys are deleted too. This cannot be undone.", "Delete "+name+"?", action{"Delete", "destructive", "delete", url, "User deleted"})),
			),
		)(ctx)
	}
}

func repairRow(u backend.User) g.Node {
	return actionRow("Repair User", userProblems(u), badge("Warning", "warning"),
		dialog("Repair", "primary", "Repair "+userName(u)+"?", action{"Repair", "", "post", "/aio/users/" + u.Id + "/repair", "User repaired"},
			g.If(u.User.Id == "", textField("Username", "name", "")),
			g.If(u.Account.Id == "", field("Role", "role", roleSelect("role", auth.Member))),
			h.Div(h.Class("text-sm text-muted-foreground"),
				g.Text("This will:"),
				h.Ul(h.Class("mt-1 grid list-disc gap-1 ps-5"), g.Map(userRepairs(u), func(repair string) g.Node { return h.Li(g.Text(repair)) })),
			),
		),
	)
}

func Policy(data string) Page {
	return editor("Policy", "/aio/policy", "Save Policy", data, "Policy saved")
}

func Config(data string) Page {
	return editor("Config", "/aio/config", "Save & Restart", data, "")
}

func Recovery(failure, config, policy string) Page {
	tabs := []string{"Config", "Error", "Policy"}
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
	return page("Unavailable", recoveryHeader(false), centered(card("headscale Is Down", "An admin needs to fix it.",
		h.A(h.Href("/aio/recovery"), h.Class("btn"), g.Text("Try Again")),
	)))
}

func editor(title, section, submit, data, msg string) Page {
	return layout(title, section,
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
	)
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

func SSH(n backend.Node, user, key string) Page {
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
					h.P(g.Text("Enter your token to confirm it’s you.")),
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

func Restarting() Page {
	return stream("update", g.Attr("targets", "body"),
		h.Div(h.ID("restarting"), h.Role("status"), h.Class("my-auto flex flex-col items-center text-center"),
			h.Span(h.Class("mb-4 size-6 rounded-full border-2 border-foreground/15 border-t-foreground motion-safe:animate-spin"), h.Aria("hidden", "true")),
			h.H1(h.Class("font-medium"), g.Text("Restarting headscale…")),
			h.P(h.Class("mt-1 text-sm text-muted-foreground"), g.Text("Saved. This page reloads when it is back.")),
		),
		scoped(restartScript),
	)
}

func KeySecret(key string) Page {
	return func(ctx context.Context) g.Node {
		return Secret(key, joinCommand(config(ctx).ServerURL, key, nil))(ctx)
	}
}

func Secret(value string, children ...g.Node) Page {
	return stream("append", g.Attr("targets", "body"), modal("secret", "none", h.Div(
		h.Header(
			h.H2(g.Text("Copy It Now")),
			h.P(g.Text("You won’t be able to see it again.")),
		),
		h.Section(h.Class("grid gap-4"), copyField(value), g.Group(children)),
		h.Footer(h.A(h.Href(""), h.Class("btn"), h.Data("turbo-action", "replace"), g.Attr("data-done"), g.Text("Done"))),
		h.Script(g.Raw("document.getElementById('secret').showModal()")),
	)))
}

func Error(err error) Page {
	return layout("Error", "", centered(card("Something Went Wrong", errorMessage(err),
		h.A(h.Href("/aio/nodes"), h.Class("btn"), g.Text("Back to Nodes")),
	)))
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
