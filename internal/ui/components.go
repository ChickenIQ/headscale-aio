package ui

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	v0 "github.com/juanfont/headscale/gen/client/headscale/v0"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func heading(title, desc string, children ...g.Node) g.Node {
	return h.Div(h.Class("mb-6 flex min-h-9 flex-wrap items-center justify-between gap-4"),
		h.Div(h.Class("min-w-0 grow sm:basis-48"),
			h.H1(h.Class("text-2xl font-semibold tracking-tight wrap-break-word"), email(title)),
			g.If(desc != "", h.P(h.Class("mt-1 whitespace-pre-line wrap-break-word text-sm text-muted-foreground"), g.Text(desc))),
		),
		h.Div(h.Class("flex shrink-0 flex-wrap items-center gap-2"), g.Group(children)),
	)
}

func back(href, label string) g.Node {
	return h.A(h.Href(href), h.Class("mb-2 inline-flex items-center gap-1 self-start text-sm text-muted-foreground transition-colors hover:text-foreground"),
		icon("", `<path d="m15 18-6-6 6-6"></path>`),
		g.Text(label),
	)
}

func icon(class, paths string) g.Node {
	return h.SVG(g.Attr("xmlns", "http://www.w3.org/2000/svg"), h.Width("16"), h.Height("16"), g.Attr("viewBox", "0 0 24 24"), g.Attr("fill", "none"), g.Attr("stroke", "currentColor"), g.Attr("stroke-width", "2"), g.Attr("stroke-linecap", "round"), g.Attr("stroke-linejoin", "round"), g.If(class != "", h.Class(class)), h.Aria("hidden", "true"), g.Raw(paths))
}

func email(s string) g.Node {
	name, domain, ok := strings.Cut(s, "@")
	if !ok {
		return g.Text(s)
	}

	return g.Group{g.Text(name + "@"), h.Wbr(), g.Text(domain)}
}

func ownerLabel(o v0.UserOrTags) g.Node {
	v := o.GetOrEmpty()
	if u, err := v.User.Get(); err == nil {
		return h.Span(g.Attr("data-copy"), email(cmp.Or(u.Name, u.LoginName)))
	}

	return h.Span(h.Class("inline-flex flex-wrap gap-1"), g.Map(v.Tags, func(t string) g.Node {
		return h.Span(h.Class("mx-0 rounded-md border-2 bg-muted px-1.5 py-0.5 font-mono text-xs after:hidden hover:border-muted-foreground"), g.Attr("data-copy"), g.Text(t))
	}))
}

func wordmark() g.Node {
	return h.P(h.Class("text-center font-semibold tracking-tight"), g.Text("headscale-aio"))
}

func decide(accept string) g.Node {
	return h.Div(h.Class("grid grid-cols-2 gap-2"), button("outline", "Reject", h.FormAttr("reject")), button("", accept))
}

func centered(children ...g.Node) g.Node {
	return h.Div(h.Class("m-auto flex w-full max-w-sm flex-col gap-6"), g.Group(children))
}

func card(title, desc string, children ...g.Node) g.Node {
	return h.Div(h.Class("card"),
		h.Header(
			h.H1(h.Class("font-semibold leading-none wrap-break-word"), g.Text(title)),
			g.If(desc != "", h.P(h.Class("whitespace-pre-line wrap-break-word"), g.Text(desc))),
		),
		h.Section(h.Class("grid gap-4"), g.Group(children)),
	)
}

func formCard(title, desc, toast string, children ...g.Node) g.Node {
	return h.Form(h.Method("post"), h.Class("w-full"), h.Data("toast", toast), card(title, desc, children...))
}

func details(children ...g.Node) g.Node {
	return h.Section(h.Class("rounded-xl border-2 bg-card p-5 max-sm:p-4"),
		h.Dl(h.Class("grid grid-cols-2 gap-x-8 gap-y-4 text-sm wrap-break-word max-sm:gap-x-4 lg:grid-cols-3 [&_dd]:mt-1 [&_dd]:min-w-0 [&_dd]:tabular-nums [&_dt]:text-xs [&_dt]:text-muted-foreground"), g.Group(children)),
	)
}

func detail(label, class string, children ...g.Node) g.Node {
	return h.Div(h.Dt(g.Text(label)), h.Dd(g.If(class != "", h.Class(class)), g.Group(children)))
}

func panelHeader(title, desc string, badge g.Node) g.Node {
	return h.Header(
		h.H2(h.Class("flex flex-wrap items-center gap-2 font-semibold"), g.Text(title), badge),
		g.If(desc != "", h.P(h.Class("mt-1 text-sm text-muted-foreground"), g.Text(desc))),
	)
}

func settingForm(title, desc, action, toast, confirm string, children ...g.Node) g.Node {
	return h.Form(h.Method("put"), h.Action(action), h.Class("grid gap-4 p-5 max-sm:p-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] sm:items-center sm:gap-8"), h.Data("toast", toast),
		g.If(confirm != "", g.Group{h.Data("turbo-confirm", "Save "+title+"?"), h.Data("text", confirm), g.Attr("data-confirm-filled")}),
		panelHeader(title, desc, nil),
		h.Div(h.Class("flex flex-wrap items-center gap-2"),
			g.Group(children),
			h.Button(h.Class("btn ms-auto"), g.Text("Save")),
		),
	)
}

func nameInput(label, value string) g.Node {
	return h.Input(h.ID("search-name"), h.Class("input min-w-0 flex-1"), h.Type("text"), h.Name("name"), h.Value(value), h.Aria("label", label), noAutofill)
}

func combobox(id, name, placeholder string, multiple bool, choices []choice, selected []string) g.Node {
	return h.Div(h.Class("combobox w-full min-w-0 flex-1"), h.Data("auto-highlight", "true"),
		h.Input(h.ID(id), h.Type("text"), h.Role("combobox"), g.If(!multiple, h.Class("input")), h.Placeholder(placeholder), noAutofill, h.Aria("autocomplete", "list"), h.Aria("expanded", "false"), h.Aria("controls", id+"-listbox")),
		g.If(!multiple, icon("combobox-trigger-icon", `<path d="m6 9 6 6 6-6"></path>`)),
		h.Div(g.Attr("data-popover"), h.Aria("hidden", "true"),
			h.Div(h.Role("listbox"), h.ID(id+"-listbox"), h.Aria("orientation", "vertical"), g.If(multiple, h.Aria("multiselectable", "true")),
				g.Map(choices, func(c choice) g.Node {
					return h.Div(h.Role("option"), h.Data("value", c.Value), g.If(slices.Contains(selected, c.Value), h.Aria("selected", "true")), g.Text(c.Label))
				}),
			),
		),
		h.Input(h.Type("hidden"), h.Name(name)),
	)
}

func actionRow(title, desc string, badge g.Node, children ...g.Node) g.Node {
	return h.Div(h.Class("flex items-center justify-between gap-4 p-5 max-sm:p-4"),
		h.Div(h.Class("min-w-0 grow"), panelHeader(title, desc, badge)),
		g.Group(children),
	)
}

func section(title string, table g.Node) g.Node {
	if table == nil {
		return nil
	}

	return h.Section(h.Class("mt-4 min-w-0"), h.H2(h.Class("mb-4 text-lg font-semibold tracking-tight"), g.Text(title)), table)
}

func rows(children ...g.Node) g.Node {
	return h.Section(h.Class("divide-y rounded-xl border-2 bg-card not-has-[>*]:hidden [&>fieldset]:divide-y"), g.Group(children))
}

func locked(lock bool, children ...g.Node) g.Node {
	return h.FieldSet(h.Class("min-w-0"), g.If(lock, g.Group{h.Disabled(), h.Title("Ask an admin to change this.")}), g.Group(children))
}

func button(variant, label string, attrs ...g.Node) g.Node {
	return h.Button(h.Class("btn"), g.If(variant != "", h.Data("variant", variant)), g.Group(attrs), g.Text(label))
}

func form(method, url, toast string, children ...g.Node) g.Node {
	return h.Form(h.Method(method), h.Action(url), h.Data("toast", toast), g.Group(children))
}

func modal(id, closedby string, children ...g.Node) g.Node {
	return h.Dialog(h.ID(id), h.Class("dialog overscroll-contain"), g.Attr("closedby", closedby), g.Group(children))
}

func badge(label, variant string) g.Node {
	return h.Span(h.Class("badge"), h.Data("variant", variant), g.Text(label))
}

func problemRow(code string) g.Node {
	title, desc := "Unknown Error", "headscale reports "+code+" for this node."
	switch code {
	case "node_name_invalid":
		title, desc = "Invalid Name", "The name isn’t a valid DNS name, so the node can’t connect. Rename it."
	case "node_expiry_invalid":
		title, desc = "Invalid Key Expiry", "The stored key expiry is out of range, so the node can’t connect. Turn key expiry off or expire the node."
	}

	return actionRow(title, desc, badge("Error", "destructive"))
}

func danger(title, desc, confirm string, submit action) g.Node {
	return rows(h.Data("tone", "danger"), actionRow(title, desc, nil, confirmButton(confirm, desc, submit)))
}

func confirmButton(title, text string, submit action, children ...g.Node) g.Node {
	return form(submit.method, submit.url, submit.toast, h.Data("turbo-confirm", title), h.Data("text", text),
		g.Group(children),
		button(submit.variant, submit.label),
	)
}

func empty(title, desc string) g.Node {
	return h.Div(h.Class("rounded-xl border-2 px-6 py-12 text-center"),
		h.P(h.Class("font-medium"), g.Text(title)),
		h.P(h.Class("mt-1 text-sm text-muted-foreground"), g.Text(desc)),
	)
}

func filters(noun string, total int, fs ...filter) g.Node {
	if total == 0 {
		return nil
	}

	label := count(total, noun)
	return h.Div(h.ID("filters-"+noun), h.Class("relative mb-4 flex flex-wrap items-center gap-2"), g.Attr("data-filters"),
		h.Div(h.Class("relative max-sm:flex-1"),
			icon("pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted-foreground", `<circle cx="11" cy="11" r="8"></circle><path d="m21 21-4.3-4.3"></path>`),
			h.Input(h.Type("search"), h.Class("input w-64 pl-9 max-sm:w-full"), h.Placeholder("Search"), h.Aria("label", "Search"), noAutofill),
		),
		h.Div(h.Class("grid auto-cols-fr grid-flow-col gap-2 max-sm:order-1 max-sm:basis-full sm:flex"),
			g.Map(fs, func(f filter) g.Node {
				if len(f.Choices) == 0 {
					return nil
				}

				return h.Details(h.Name("filter"), h.Class("sm:relative"),
					h.Summary(h.Class("btn list-none max-sm:w-full max-sm:justify-start max-[359px]:gap-1 max-[359px]:px-1.5"), h.Data("variant", "outline"),
						g.Text(f.Label),
						h.Span(g.Attr("data-n"), h.Class("tabular-nums")),
						icon("text-muted-foreground max-sm:ml-auto", `<path d="m6 9 6 6 6-6"></path>`),
					),
					h.Div(h.Class("absolute top-full left-0 z-10 mt-1 grid max-h-80 min-w-44 gap-0.5 overflow-y-auto rounded-2xl border-2 bg-popover p-1 shadow-lg max-sm:w-full"),
						g.If(f.Label == "Owner", h.Input(h.Type("text"), h.Class("mb-1 border-b bg-transparent px-2 py-1.5 text-base outline-none sm:text-sm"), h.Placeholder("Search owners"), h.Aria("label", "Search Owner"), noAutofill, g.Attr("data-choices"))),
						g.Map(f.Choices, func(c choice) g.Node {
							return h.Label(h.Class("flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 text-sm whitespace-nowrap hover:bg-accent"),
								h.Input(h.Type("checkbox"), h.Class("input"), h.Name(strings.ToLower(f.Label)), h.Value(c.Value)),
								g.Text(c.Label),
							)
						}),
					),
				)
			}),
		),
		h.Span(h.Class("ml-auto text-sm whitespace-nowrap text-muted-foreground tabular-nums max-sm:ml-2"), h.Data("count", label), g.Text(label)),
	)
}

func table(headers []string, sorted string, placeholder g.Node, body g.Group) g.Node {
	if len(body) == 0 {
		return placeholder
	}

	return h.Div(h.Class("table-container rounded-xl border-2 bg-card"),
		h.Table(h.Class("table min-w-160 [&_td]:px-4 [&_td]:py-3 [&_td]:tabular-nums [&_th]:h-10 [&_th]:bg-muted/40 [&_th]:px-4 [&_th]:text-xs [&_th]:font-medium [&_th]:text-muted-foreground"),
			h.THead(h.Tr(g.Map(headers, func(header string) g.Node {
				return h.Th(g.Attr("data-sort"), g.If(header == sorted, h.Aria("sort", "ascending")), h.Button(h.Type("button"), h.Class("inline-flex items-center gap-1 hover:text-foreground"), g.Text(header)))
			}))),
			h.TBody(h.Style("visibility: hidden"), body),
		),
		scoped(sortScript),
		h.P(h.Class("px-4 py-12 text-center text-sm text-muted-foreground"), g.Attr("data-no-matches"), g.Attr("hidden"), g.Text("Nothing matches your filters.")),
	)
}

func dialog(trigger, variant, title string, submit action, children ...g.Node) g.Node {
	return g.Group{command(submit.url, "show-modal", variant, trigger), formModal(title, submit, nil, children...)}
}

func formModal(title string, submit action, extra g.Node, children ...g.Node) g.Node {
	return modal(submit.url, "any",
		form(submit.method, submit.url, submit.toast,
			h.Header(h.H2(g.Text(title))),
			h.Section(h.Class("grid gap-4"), g.Group(children)),
			h.P(h.Class("rounded-lg border-2 border-destructive/25 px-3 py-2 text-sm whitespace-pre-line wrap-break-word first-letter:uppercase empty:hidden"), h.Role("alert"), g.Attr("data-error")),
			h.Footer(
				extra,
				command(submit.url, "close", "outline", "Cancel"),
				button(submit.variant, submit.label),
			),
		),
	)
}

var noAutofill = g.Group{h.AutoComplete("off"), h.SpellCheck("false")}

func field(label, id string, children ...g.Node) g.Node {
	return h.Div(h.Class("field"), h.Label(h.For(id), g.Text(label)), g.Group(children))
}

func textField(label, name, placeholder string) g.Node {
	return field(label, "search-"+name,
		h.Input(h.ID("search-"+name), h.Class("input"), h.Type("text"), h.Name(name), h.Placeholder(placeholder), noAutofill),
	)
}

func tokenField(label, autocomplete string) g.Node {
	return field(label, "token",
		h.Input(h.ID("token"), h.Class("input"), h.Type("password"), h.Name("token"), h.AutoComplete(autocomplete), h.SpellCheck("false"), h.Required(), h.AutoFocus()),
	)
}

func daysField(id, value string) g.Node {
	return field("Expires in days (0 = never)", id,
		h.Input(h.ID(id), h.Class("input"), h.Type("number"), h.Name("days"), h.Value(value), h.Min("0"), h.Required()),
	)
}

func toggle(name, title, desc string) g.Node {
	return h.Label(h.Class("flex cursor-pointer items-center gap-3 rounded-lg border-2 p-3 transition-colors hover:bg-muted/40"),
		h.Input(h.Type("checkbox"), h.Class("input shrink-0"), h.Name(name), h.Value("1")),
		h.Span(h.Class("grid gap-0.5"),
			h.Span(h.Class("text-sm font-medium"), g.Text(title)),
			h.Span(h.Class("text-xs text-muted-foreground"), g.Text(desc)),
		),
	)
}

func joinCommand(server, key string, tags []v0.Tag) g.Node {
	choices := tagChoices(tags, nil)
	return h.Div(h.Class("grid gap-3"), h.Data("server", server), h.Data("key", key),
		h.Div(h.Class("-mb-1 flex items-center justify-between text-xs text-muted-foreground"),
			h.Span(g.Text("Join Command")),
			h.A(h.Href("https://tailscale.com/download"), h.Target("_blank"), h.Rel("noreferrer"), h.Class("hover:text-foreground"), g.Text("Download Tailscale ↗")),
		),
		copyField(""),
		h.Div(h.Class("grid grid-cols-2 gap-2 text-sm"), g.Map(joinFlags, func(f choice) g.Node {
			return h.Label(h.Class("flex items-center gap-2"), h.Input(h.Type("checkbox"), h.Class("input"), h.Name(f.Value), g.If(f.Value == "--accept-dns", h.Checked())), g.Text(" "+f.Label))
		})),
		h.Div(h.Class("grid grid-cols-2 gap-x-2 gap-y-4"),
			h.Div(g.If(len(choices) == 0, h.Class("col-span-2")), textField("Hostname", "--hostname", "my-server")),
			g.If(len(choices) > 0, field("Tags", "join-tags", combobox("join-tags", "--advertise-tags", "none", true, choices, nil))),
			h.Div(h.Class("col-span-2"), textField("Subnet Routes", "--advertise-routes", "192.168.1.0/24,10.0.0.0/8")),
		),
		scoped(joinScript),
	)
}

func copyField(value string) g.Node {
	return h.Div(h.Class("flex w-full gap-2"),
		h.Input(h.Class("input font-mono text-base sm:text-[13px]"), h.ReadOnly(), h.Value(value), h.Aria("label", "Value to copy")),
		button("outline", "Copy", h.Type("button"), g.Attr("onclick", "this.previousElementSibling.select(); document.execCommand('copy'); this.textContent = 'Copied'")),
	)
}

func logout() g.Node {
	return form("post", "/aio/logout", "", button("outline", "Log Out", h.Data("size", "sm")))
}

func dot(s string) g.Node {
	return h.Span(h.Class("size-2 shrink-0 rounded-full bg-muted-foreground/50 data-[s=online]:bg-success data-[s=valid]:bg-success data-[s=expired]:bg-destructive data-[s=revoked]:bg-destructive data-[s=pending]:bg-warning"), h.Data("s", s), h.Aria("hidden", "true"))
}

func keyStatus(state string, expiry time.Time) g.Node {
	label, verb := capitalize(state), "Expires "
	if state == "valid" {
		label = since(expiry)
	}

	if expiry.Before(time.Now()) {
		verb = "Expired "
	}

	return h.Span(h.Class("inline-flex items-center gap-2"),
		g.If(since(expiry) != "Never", h.Data("tooltip", verb+expiry.Format("Jan 2, 2006 15:04 MST"))),
		dot(state), g.Text(label),
	)
}

func statusDot(s string) g.Node {
	return h.Span(h.Class("inline-flex items-center gap-2 capitalize"), dot(s), g.Text(s))
}

func userSelect(id, label, selected string, a auth.Account, users []backend.User) g.Node {
	var choices []choice
	placeholder := "Search users"
	if selected == "" {
		placeholder, choices = "None", []choice{{"", "None"}}
	}

	for _, u := range users {
		if a.CanAccess(u.Id) && u.Account.Id != "" && u.User.Id != "" {
			choices = append(choices, choice{u.Id, u.Name})
		}
	}

	return field(label, id, combobox(id, id, placeholder, false, choices, []string{selected}))
}

func roleSelect(id string, selected auth.Role) g.Node {
	return h.Select(h.ID(id), h.Name("role"), h.Class("select min-h-9 w-full min-w-0 flex-1"), h.Aria("label", "Role"),
		g.Map([]auth.Role{auth.Admin, auth.Member, auth.Viewer}, func(r auth.Role) g.Node {
			return h.Option(h.Value(string(r)), g.If(r == selected, h.Selected()), g.Text(capitalize(string(r))))
		}),
	)
}

const sortScript = `
const th = document.currentScript.previousElementSibling.querySelector('[aria-sort]')
sortTable(th, th.ariaSort)
`

const joinScript = `
const b = document.currentScript.parentElement;
const update = () => {
	const cmd = ['tailscale up --login-server', b.dataset.server];
	if (b.dataset.key) cmd.push('--authkey', b.dataset.key);
	for (const c of b.querySelectorAll('[type=checkbox]')) if (c.checked !== c.defaultChecked) cmd.push(c.checked ? c.name : c.name + '=false');
	for (const i of b.querySelectorAll('[type=text][name]')) if (i.value.trim()) cmd.push(i.name + '=' + i.value.replaceAll(' ', ''));
	for (const i of b.querySelectorAll('[type=hidden][name]')) {
		const v = JSON.parse(i.value || '[]');
		if (v.length) cmd.push(i.name + '=' + v.join(','));
	}
	b.querySelector('input[readonly]').value = cmd.join(' ');
};
b.oninput = b.onchange = update;
update();
`
