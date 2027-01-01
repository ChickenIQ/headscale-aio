package ui

import (
	"context"
	"strings"

	"github.com/chickeniq/headscale-aio/internal/auth"
	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

func ErrorToast(err error) Page {
	return stream("append", g.Attr("target", "toaster"), h.Li(h.Class("toast"), h.Data("category", "error"), h.Role("alert"), h.Data("duration", "10000"),
		h.Div(h.Class("toast-content"),
			icon("", `<path d="M15.312 2a2 2 0 0 1 1.414.586l4.688 4.688A2 2 0 0 1 22 8.688v6.624a2 2 0 0 1-.586 1.414l-4.688 4.688a2 2 0 0 1-1.414.586H8.688a2 2 0 0 1-1.414-.586l-4.688-4.688A2 2 0 0 1 2 15.312V8.688a2 2 0 0 1 .586-1.414l4.688-4.688A2 2 0 0 1 8.688 2z"></path><path d="m15 9-6 6"></path><path d="m9 9 6 6"></path>`),
			h.Section(h.H2(h.Class("whitespace-pre-line first-letter:uppercase"), g.Text(errorMessage(err)))),
			h.Footer(h.Button(h.Type("button"), h.Class("btn"), h.Data("variant", "ghost"), h.Data("size", "icon-sm"), h.Aria("label", "Close"),
				icon("", `<path d="M18 6 6 18"></path><path d="m6 6 12 12"></path>`),
			)),
		),
	))
}

func layout(title, section string, children ...g.Node) Page {
	return func(ctx context.Context) g.Node {
		return page(title, nav(ctx, section), children...)(ctx)
	}
}

func detailPage(title, desc, section, parent string, action g.Node, children ...g.Node) Page {
	return layout(title, section,
		back(section, parent),
		heading(title, desc, action),
		h.Div(h.Class("grid gap-4"), g.Group(children)),
	)
}

func page(title string, header g.Node, children ...g.Node) Page {
	return static(h.Doctype(h.HTML(h.Lang("en"), h.Class("dark"),
		h.Head(
			h.Meta(h.Charset("utf-8")),
			h.Meta(h.Name("viewport"), h.Content("width=device-width, initial-scale=1, interactive-widget=resizes-content")),
			h.Meta(h.Name("color-scheme"), h.Content("dark")),
			h.Meta(h.Name("darkreader-lock")),
			h.Meta(h.Name("theme-color"), h.Content("#000000")),
			h.Meta(h.Name("turbo-prefetch"), h.Content("false")),
			h.Meta(h.Name("turbo-refresh-scroll"), h.Content("preserve")),
			h.TitleEl(g.Text(title+" - headscale-aio")),
			stylesheet("https://cdn.jsdelivr.net/npm/basecoat-css@1.5.2/dist/basecoat.cdn.min.css", "sha384-qwPwcTHoLToVmLD5lx+dK2RwIwf59/YD0flYXQi4DGrMinHpzEhl/SzXzQWc+Pbe"),
			h.StyleEl(
				fontFace("Geist", "geist-sans/Geist-Variable.woff2", "73%", "0%"),
				fontFace("Geist Input", "geist-sans/Geist-Variable.woff2", "101%", "28%"),
				fontFace("Geist Mono", "geist-mono/GeistMono-Variable.woff2", "73%", "0%"),
				fontFace("Geist Mono Input", "geist-mono/GeistMono-Variable.woff2", "normal", "normal"),
			),
			h.StyleEl(h.Type("text/tailwindcss"), g.Raw(style)),
			script("https://cdn.jsdelivr.net/npm/@tailwindcss/browser@4.3.5/dist/index.global.js", "sha384-t+qLIxS5zM/KF99/doWY+dxTsavdvgayaZt8A9ntLsUjEkiXzYl5M3Ij8zVFPL9j", false),
			script("https://cdn.jsdelivr.net/npm/basecoat-css@1.5.2/dist/js/basecoat.min.js", "sha384-gYT2Gfpo9wLoQs5e4qLNg4hlne5rfcfgGxGyDet15u/S1pqbDkikEs4EW0PGizEv", true),
			script("https://cdn.jsdelivr.net/npm/basecoat-css@1.5.2/dist/js/combobox.min.js", "sha384-ROMC+YlRqm5vkeD7jJMrG9w+8xQV9DLWY/Wr/xFpSSO4dZ1tRkkq4gJ49fpBDTqp", true),
			script("https://cdn.jsdelivr.net/npm/basecoat-css@1.5.2/dist/js/toast.min.js", "sha384-Fw0j2PZt2QRmz5VQmnFS2O2uvLU+T1mVZBlTPNo+H7ap/6jJ5/5D17ET+p3Y17un", true),
			script("https://cdn.jsdelivr.net/npm/@hotwired/turbo@8.0.23/dist/turbo.es2017-umd.js", "sha384-2ePXINFSJiSCWUJkjFJGYdr2kyM132s7uBi9k+JISp4P+AjN9DXn4H/1enWEHu36", true),
			h.Script(h.Data("turbo-track", "reload"), g.Raw(appScript)),
			script("https://cdn.jsdelivr.net/npm/ace-builds@1.45.2/src-min-noconflict/ace.js", "sha384-yFIVH+Hs0mSBfPOms35Mea9z4rgsTORbiDmp261RcsdCJO5UporcOo/Owq7SqrZ8", true),
			script("https://cdn.jsdelivr.net/npm/ace-builds@1.45.2/src-min-noconflict/mode-json5.js", "sha384-KVBFBepxcThpCrEs0Ea8oQlrrY3+s1HUPl0Sh4V7dWORXxUTy0Ova/vc7QaPAiNs", true),
			script("https://cdn.jsdelivr.net/npm/ace-builds@1.45.2/src-min-noconflict/ext-searchbox.js", "sha384-LRJtdX7s/2zXGXuVjTTV2HRBTxhSnH1RSz7octXy7QHaXSlmCvRe2esC66Ox4l8o", true),
		),
		h.Body(h.Class("flex min-h-dvh flex-col"),
			header,
			h.Main(h.Class("mx-auto flex w-full max-w-7xl flex-1 flex-col px-4 py-6 sm:px-6"), g.Group(children)),
			modal("confirm", "any",
				h.Form(h.Method("dialog"),
					h.Header(h.H2()),
					h.Section(),
					h.Footer(
						command("confirm", "close", "outline", "Cancel"),
						h.Button(h.Class("btn"), h.Value("ok")),
					),
				),
			),
			h.Div(h.ID("backdrop")),
			h.Ol(h.ID("toaster"), h.Class("toaster"), h.Aria("live", "polite")),
		),
	)))
}

func static(n g.Node) Page {
	return func(context.Context) g.Node { return n }
}

func nav(ctx context.Context, section string) g.Node {
	a := auth.CurrentAccount(ctx)
	if !a.AtLeast(auth.Viewer) {
		return nil
	}

	url := config(ctx).ServerURL
	return h.Header(h.Class("sticky -top-14 z-20 border-b bg-background md:top-0"),
		h.Div(h.Class("mx-auto flex h-14 max-w-7xl items-center gap-4 px-4 sm:px-6"),
			h.A(h.Href("/aio/"), h.Class("shrink-0 font-semibold tracking-tight"), g.Text("headscale-aio")),
			h.Div(h.Class("max-md:hidden"), tabs(a, section)),
			h.Div(h.Class("ml-auto flex min-w-0 items-center gap-3"),
				g.If(a.AtLeast(auth.Admin), h.A(h.Href("/aio/config"), h.Class("badge"), h.Data("variant", "warning"), h.Data("server-url", url), h.Data("tooltip", "Devices connect to "+url+", not this address."), h.Data("side", "bottom"), g.Attr("hidden"), g.Text("URL Mismatch"))),
				logout(),
			),
		),
		h.Div(h.Class("overflow-x-auto px-3 sm:px-5 md:hidden"), tabs(a, section)),
	)
}

func tabs(a auth.Account, section string) g.Node {
	admin := a.AtLeast(auth.Admin)
	return h.Nav(h.Aria("label", "Main"), h.Class("tabs"), h.Data("variant", "line"),
		navLink(section, "/aio/nodes", "Nodes"),
		navLink(section, "/aio/users", "Users"),
		navLink(section, "/aio/keys", "Keys"),
		g.If(admin, navLink(section, "/aio/policy", "Policy")),
		g.If(admin, navLink(section, "/aio/config", "Config")),
	)
}

func navLink(section, href, label string) g.Node {
	return h.A(h.Href(href), g.If(strings.HasPrefix(section, href), h.Aria("current", "page")), g.Text(label))
}

func command(target, cmd, variant, label string) g.Node {
	return button(variant, label, h.Type("button"), g.Attr("commandfor", target), g.Attr("command", cmd))
}

func scoped(js string) g.Node {
	return h.Script(g.Raw("{\n" + js + "}"))
}

func stream(action string, target g.Node, children ...g.Node) Page {
	return static(g.El("turbo-stream", g.Attr("action", action), target, h.Template(children...)))
}

func stylesheet(href, integrity string) g.Node {
	return h.Link(h.Rel("stylesheet"), h.Href(href), h.Integrity(integrity), h.CrossOrigin("anonymous"))
}

func script(src, integrity string, deferred bool) g.Node {
	return h.Script(h.Src(src), h.Integrity(integrity), h.CrossOrigin("anonymous"), g.If(deferred, h.Defer()))
}

func fontFace(family, file, ascent, descent string) g.Node {
	return g.Raw(`@font-face { font-family: "` + family + `"; src: url("https://cdn.jsdelivr.net/npm/geist@1.10.0/dist/fonts/` + file + `"); font-weight: 100 900; font-display: swap; ascent-override: ` + ascent + `; descent-override: ` + descent + `; }`)
}

const style = `
@theme {
	--font-sans: "Geist", ui-sans-serif, system-ui, sans-serif;
	--font-mono: "Geist Mono", ui-monospace, SFMono-Regular, Menlo, monospace;
}
@theme inline {
	--color-card: var(--card);
	--color-muted: var(--muted);
	--color-muted-foreground: var(--muted-foreground);
	--color-accent: var(--accent);
	--color-popover: var(--popover);
	--color-background: var(--background);
	--color-foreground: var(--foreground);
	--color-destructive: var(--destructive);
	--color-warning: var(--warning);
	--color-success: var(--success);
	--color-info: var(--info);
}
:root.dark {
	--background: #000000;
	--foreground: #ededed;
	--card: #0a0a0a;
	--card-foreground: #ededed;
	--popover: #0a0a0a;
	--popover-foreground: #ededed;
	--primary: #ededed;
	--primary-foreground: #0a0a0a;
	--secondary: #1a1a1a;
	--secondary-foreground: #ededed;
	--muted: #1a1a1a;
	--muted-foreground: #a1a1a1;
	--accent: #1f1f1f;
	--accent-foreground: #ededed;
	--destructive: #e5484d;
	--warning: #ffc53d;
	--success: #30a46c;
	--info: #0090ff;
	--border: rgb(255 255 255 / 0.1);
	--input: var(--border);
	--radius: 0.375rem;
	--radius-sm: 0.25rem;
	--radius-lg: var(--radius);
	--radius-xl: var(--radius);
	--radius-2xl: 0.75rem;
}
[data-tone=danger] { @apply border-destructive/25; }
.card, .dialog > *, .combobox [data-popover] { --tw-ring-shadow: 0 0 0 2px var(--border); }
.btn[data-variant=outline], .badge, .input, select.select, .combobox-chips, .toast { @apply border-2; }
[data-tooltip]::before { @apply w-max max-w-[min(18rem,65vw)] py-2.5 [text-box:trim-both_cap_alphabetic] border-2 bg-popover font-sans font-normal text-start whitespace-normal wrap-break-word text-foreground shadow-lg; }
.combobox:has([aria-selected=true]) input::placeholder { color: transparent; }
input { font-family: "Geist Input", sans-serif; }
input.font-mono { font-family: "Geist Mono Input", monospace; }
.combobox [role=listbox] { max-height: 17rem; scrollbar-width: none; }
.dialog > *, .combobox [data-popover] { @apply rounded-2xl; }
.combobox [data-popover] { max-width: 100%; transition: none; }
.combobox [role=option] { @apply rounded-md whitespace-normal wrap-anywhere; }
.combobox-chips > input:first-child { @apply ps-1; }
.combobox-chip ~ input:not(:focus) { @apply -ms-1.5 min-w-0; transition: 0s 0.2s; }
.card { overflow: visible; }
nav.tabs { @apply h-11 p-0 max-md:w-full max-md:gap-[clamp(0px,calc((100vw-320px)/5),1rem)] md:h-14; }
nav.tabs > a { @apply h-full px-1 font-normal max-md:flex-1 max-md:border-0 md:px-3; }
nav.tabs > a::after { @apply inset-x-1 bottom-0 rounded-full md:inset-x-3; }
.badge { @apply h-auto overflow-visible rounded-md; }
fieldset:disabled :is(label, .combobox) { @apply pointer-events-none opacity-50; }
.btn[data-variant=destructive] { @apply bg-[#b4232a] text-white hover:bg-[#b4232a]/80; }
.badge[data-variant=destructive] { @apply border-destructive/25 bg-transparent text-destructive; }
.badge[data-variant=warning] { @apply border-warning/25 bg-transparent text-warning; }
.badge[data-variant=info] { @apply border-info/25 bg-transparent text-info; }
.toaster .toast section { @apply cursor-text select-text; }
tbody tr:has(a) { cursor: pointer; }
tbody tr:has(a.sr-only:focus-visible) { outline: 2px solid var(--ring); outline-offset: -2px; }
th[aria-sort=ascending] button::after { content: "↓"; }
th[aria-sort=descending] button::after { content: "↑"; }
select.select, select.select::picker(select) { appearance: base-select; }
select.select { align-items: center; }
select.select::picker-icon { display: none; }
select.select::picker(select) { @apply mt-1 rounded-2xl border-2 bg-popover p-1 shadow-lg; width: anchor-size(width); position-try-order: normal; border-color: var(--border); }
select.select option { @apply rounded-md px-1.5 py-1.5 text-sm whitespace-normal wrap-anywhere; }
select.select option:is(:hover, :focus-visible, :checked) { @apply bg-accent; }
select.select option::checkmark { display: none; }
.ace_editor.ace-basecoat {
	background: var(--card);
	line-height: 1.6;

	& .ace_gutter { background: var(--card); color: var(--muted-foreground); }
	& .ace_gutter-active-line { background: none; }
	&.ace_focus .ace_gutter-selected { color: var(--foreground); }
	& .ace_selection { background: color-mix(in oklab, var(--foreground) 15%, transparent); }
	& .ace_hidden-cursors .ace_cursor { opacity: 0; }
	& .ace_bracket { border: 1px solid var(--border); }
	& .ace_fold { background: var(--accent); border: none; border-radius: 4px; color: var(--muted-foreground); height: auto; margin: 0; vertical-align: baseline; line-height: inherit; pointer-events: none; }
	& .ace_indent-guide { background: none; box-shadow: inset -1px 0 var(--border); }
	& .ace_comment { color: #6f6f6f; font-style: italic; }
	& :is(.ace_variable, .ace_meta.ace_tag) { color: var(--info); }
	& .ace_string { color: var(--success); }
	& .ace_constant { color: #78a9ff; }
	& :is(.ace_boolean, .ace_constant.ace_language) { color: var(--warning); }

	& :is(.ace_mobile-menu, .ace_search) { background: var(--popover); border: 2px solid var(--border); box-shadow: 0 10px 15px -3px rgb(0 0 0 / 0.5); font: 0.875rem/1.25rem var(--font-sans); }
	& .ace_mobile-menu { color: var(--foreground); border-radius: var(--radius-2xl); padding: 0.25rem; }
	& .ace_mobile-button { padding: 0.375rem 0.5rem; border-radius: var(--radius); }
	& .ace_mobile-button:active { background: var(--accent); }

	& .ace_search { top: 0.5rem; right: 0.5rem; display: grid; gap: 0.375rem; width: min(22rem, calc(100% - 1rem)); padding: 0.375rem; border-radius: var(--radius-2xl); color: var(--muted-foreground); }
	& :is(.ace_search_form, .ace_replace_form, .ace_search_options) { display: flex; align-items: center; gap: 0.25rem; margin: 0; line-height: inherit; }
	& .ace_search_form { margin-right: 2rem; }
	& .ace_search_field { flex: 1; min-width: 0; height: 2rem; padding: 0 0.5rem; border: 2px solid var(--border); border-radius: var(--radius); background: var(--card); color: var(--foreground); box-sizing: border-box; }
	& :is(.ace_searchbtn, .ace_button) { display: inline-flex; align-items: center; justify-content: center; height: 2rem; min-width: 2rem; margin: 0; padding: 0 0.5rem; border: 0; border-radius: var(--radius); background: none; color: var(--foreground); opacity: 1; }
	& :is(.ace_searchbtn, .ace_button):hover, & .ace_button.checked { background: var(--accent); }
	& :is(.ace_searchbtn.prev, .ace_searchbtn.next)::after { border-color: var(--muted-foreground); }
	& .ace_search_counter { float: none; margin-right: auto; padding: 0 0.25rem; font: inherit; }
	& .ace_search_form.ace_nomatch { outline: 0; }
	& .ace_search_form.ace_nomatch .ace_search_field { border-color: var(--destructive); }
	& .ace_searchbtn_close { top: 0.875rem; right: 0.75rem; filter: invert(1); }
}
@layer base {
	html { scroll-behavior: auto; scrollbar-gutter: stable; }
	*, ::before, ::after { border-color: var(--border); }
	::selection { background: color-mix(in oklab, var(--foreground) 15%, transparent); }
	a, button, input, select, label { touch-action: manipulation; -webkit-tap-highlight-color: transparent; }
	@media (max-width: 639px) {
		.input, .select { font-size: 16px; }
	}
}
@layer components {
	[data-tooltip]:not(:hover, :focus-visible)::before { @apply hidden; }
	[data-copy] { @apply -mx-1 cursor-pointer rounded p-1 hover:bg-muted; }
	[data-copy]::after { content: ""; @apply ms-1 inline-block size-3 align-[-1px] bg-current opacity-0; mask: url("data:image/svg+xml,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><rect width='14' height='14' x='8' y='8' rx='2'/><path d='M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2'/></svg>") center / contain no-repeat; }
	[data-copy]:hover::after { @apply opacity-100; }
	.dialog { @apply text-start whitespace-normal; }
	.dialog > * { @apply duration-150; }
	.dialog::backdrop { @apply bg-transparent backdrop-blur-none; }
	#backdrop { @apply pointer-events-none fixed inset-0 z-40 bg-black/50 opacity-0 backdrop-blur-sm transition-opacity duration-150; }
	#backdrop.open { @apply opacity-100; }
	.dialog > * > header > h2 { @apply text-base wrap-anywhere; }
	@media (max-height: 40rem), (max-width: 639px) and (max-height: 48rem) {
		.dialog > * > section { @apply -m-1 overflow-y-auto p-1 outline-none; }
	}
	form[aria-busy=true] button:not([type=button], [form]) {
		@apply pointer-events-none;
		&::before { content: ""; @apply size-0 shrink-0 rounded-full border-0 border-current border-r-transparent -me-2 opacity-0; animation: appear 0s 200ms forwards, spin 0.6s linear infinite; }
		@media (prefers-reduced-motion) { &::before { animation-name: appear; } }
	}
	@keyframes spin { to { rotate: 360deg; } }
	@keyframes appear { to { width: 0.875rem; height: 0.875rem; border-width: 2px; margin-inline-end: 0; opacity: 1; } }
}
`

const appScript = `
document.addEventListener('submit', e => window.Turbo || e.target.dataset.turbo === 'false' || e.preventDefault())
document.addEventListener('keydown', e => {
	const editor = document.querySelector('.editor')
	if (!editor || e.key !== 's' || !(e.ctrlKey || e.metaKey)) return
	e.preventDefault()
	if (!e.repeat) editor.closest('form').requestSubmit()
})
let notice
document.addEventListener('turbo:submit-end', e => {
	submitting--
	syncBackdrop()
	if (!e.detail.success) return
	forget()
	if (e.detail.fetchResponse.location.pathname === '/aio/login') return
	e.target.closest('dialog')?.close()
	notice = e.target.dataset.toast
})
document.addEventListener('turbo:before-stream-render', e => {
	const error = document.querySelector('dialog[open] [data-error]')
	if (!error || e.target.target !== 'toaster') return
	e.preventDefault()
	error.textContent = e.target.templateContent.querySelector('h2').textContent
})
document.addEventListener('beforetoggle', e => {
	if (e.newState === 'open') e.target.querySelector('[data-error]')?.replaceChildren()
}, true)
let submitting = 0, hideBackdrop
const syncBackdrop = () => {
	const backdrop = document.getElementById('backdrop')
	clearTimeout(hideBackdrop)
	if (document.querySelector('dialog.dialog[open]')) return backdrop.classList.add('open')
	if (!submitting) hideBackdrop = setTimeout(() => backdrop.classList.remove('open'), 50)
}
document.addEventListener('toggle', syncBackdrop, true)
document.addEventListener('turbo:submit-start', () => submitting++)
document.addEventListener('click', e => {
	const done = e.target.closest('[data-done]')
	if (!done || !window.Turbo) return
	e.preventDefault()
	done.closest('dialog').close()
	setTimeout(() => Turbo.visit(location.href, { action: 'replace' }), 150)
})
const confirmDialog = (title, form, submitter) => new Promise(resolve => {
	if ('confirmFilled' in form.dataset && ![...new FormData(form).values()].some(v => v && v !== '[]')) return resolve(true)
	const dialog = document.getElementById('confirm')
	const ok = dialog.querySelector('[value=ok]')
	dialog.querySelector('h2').textContent = title
	dialog.querySelector('section').textContent = form.dataset.text
	ok.textContent = submitter.textContent
	ok.dataset.variant = submitter.dataset.variant === 'destructive' ? 'destructive' : 'primary'
	dialog.returnValue = ''
	dialog.addEventListener('close', () => resolve(dialog.returnValue === 'ok'), { once: true })
	dialog.showModal()
})
const unsaved = () => [...document.querySelectorAll('.editor')].some(e => e.changed?.())
const forget = () => document.querySelectorAll('.editor').forEach(e => e.changed = null)
addEventListener('beforeunload', e => unsaved() && e.preventDefault())
const confirmLeave = async (e, leave) => {
	if (!unsaved()) return
	e.preventDefault()
	const discard = await confirmDialog('Discard Changes?', { dataset: { text: 'Your edits haven’t been saved.' } }, { textContent: 'Discard', dataset: { variant: 'destructive' } })
	if (!discard) return
	forget()
	leave()
}
document.addEventListener('turbo:before-visit', e => confirmLeave(e, () => Turbo.visit(e.detail.url)))
window.navigation?.addEventListener('navigate', e => {
	if (e.navigationType === 'traverse' && e.cancelable) confirmLeave(e, () => navigation.traverseTo(e.destination.key))
})
let sorted = {}
const sortTable = (th, dir) => {
	const body = th.closest('table').tBodies[0]
	const key = (tr, i) => tr.cells[i].dataset.sort ?? tr.cells[i].textContent.trim()
	const compare = (a, b, i) => key(a, i).localeCompare(key(b, i), undefined, { numeric: true })
	const rows = [...body.rows].sort((a, b) => compare(a, b, th.cellIndex) || compare(a, b, 0))
	dir ??= th.ariaSort === 'ascending' ? 'descending' : 'ascending'
	if (dir === 'descending') rows.reverse()
	th.parentElement.querySelectorAll('th').forEach(h => h.ariaSort = null)
	th.ariaSort = dir
	body.append(...rows)
	body.style.visibility = ''
}
let filtered = {}
document.addEventListener('turbo:before-cache', () => document.querySelectorAll('#secret, .toast').forEach(e => e.remove()))
document.addEventListener('turbo:load', () => {
	Turbo.config.forms.confirm = confirmDialog
	if (notice) document.getElementById('toaster').toast({ category: 'success', title: notice })
	notice = ''
	document.querySelectorAll('[data-server-url]').forEach(b => b.hidden = URL.parse(b.dataset.serverUrl)?.origin === location.origin)
	if (location.pathname === filtered.path && !location.search) history.replaceState(history.state, '', location.pathname + filtered.search)
	const params = new URLSearchParams(location.search)
	document.querySelectorAll('[data-filters]').forEach(bar => {
		bar.querySelector('[type=search]').value = params.get('q') ?? ''
		bar.querySelectorAll('[type=checkbox]').forEach(c => c.checked = !!params.get(c.name)?.split(',').includes(c.value))
		bar.dispatchEvent(new Event('input', { bubbles: true }))
	})
	if (sorted.path !== location.pathname) sorted = {}
	const th = document.querySelectorAll('thead th')[sorted.column]
	if (th) sortTable(th, sorted.dir)
})
document.addEventListener('pointerdown', e => e.target.closest('.toast section') && e.stopPropagation(), true)
document.addEventListener('input', e => {
	const bar = e.target.closest('[data-filters]')
	if (!bar) return
	if (e.target.matches('[data-choices]')) {
		const q = e.target.value.trim().toLowerCase()
		e.target.parentElement.querySelectorAll('label').forEach(l => l.hidden = !l.textContent.toLowerCase().includes(q))
		return
	}
	const search = bar.querySelector('[type=search]')
	const q = search.value.trim().toLowerCase()
	const picked = {}
	bar.querySelectorAll(':checked').forEach(c => (picked[c.name] ??= []).push(c.value))
	bar.querySelectorAll('details').forEach(d => d.querySelector('[data-n]').textContent = d.querySelectorAll(':checked').length || '')
	const rows = [...bar.nextElementSibling.querySelectorAll('tbody tr')]
	const match = tr => tr.textContent.toLowerCase().includes(q) && Object.entries(picked).every(([k, vs]) => tr.dataset[k]?.split(' ').some(v => vs.includes(v)))
	rows.forEach(tr => tr.hidden = !match(tr))
	const shown = rows.filter(tr => !tr.hidden).length
	bar.nextElementSibling.querySelector('[data-no-matches]')?.toggleAttribute('hidden', shown || !rows.length)
	const total = bar.querySelector('[data-count]')
	total.textContent = (shown < rows.length ? shown + ' of ' : '') + total.dataset.count
	const params = new URLSearchParams(picked)
	if (search.value) params.set('q', search.value)
	history.replaceState(history.state, '', location.pathname + (params.size ? '?' + params.toString().replaceAll('%2C', ',') : ''))
	filtered = { path: location.pathname, search: location.search }
})
document.addEventListener('input', e => {
	const box = e.target.closest('.combobox')
	if (box?.value) box.dataset.last = box.value
}, true)
const settle = e => {
	const box = e.target.closest?.('.combobox')
	if (!box?.setValue) return
	const multiple = Array.isArray(box.value)
	if (multiple ? !e.target.value : box.value) return
	if (e.type === 'keydown') e.preventDefault()
	const pick = e.target.value ? box.querySelector('.active')?.dataset.value : null
	box.setValue(multiple ? [...box.value, pick] : pick ?? box.dataset.last)
	box.close()
}
document.addEventListener('click', e => {
	if (!e.target.matches('.combobox-chips')) return
	const input = e.target.querySelector('input')
	input.focus()
	input.click()
})
document.addEventListener('focusout', settle, true)
document.addEventListener('keydown', e => e.key === 'Enter' && settle(e))
document.addEventListener('click', e => {
	if (getSelection().toString()) return
	const copy = e.target.closest('[data-copy]')
	if (copy) {
		const t = document.createElement('textarea')
		t.value = copy.textContent.trim()
		document.body.append(t)
		t.select()
		document.execCommand('copy')
		t.remove()
		return document.getElementById('toaster').toast({ category: 'success', title: 'Copied' })
	}
	const tr = e.target.closest('tbody tr')
	if (tr && !e.target.closest('a, button, input, label, summary')) tr.querySelector('a')?.click()
})
document.addEventListener('click', e => {
	document.querySelectorAll('details[name=filter][open]').forEach(d => d.contains(e.target) || (d.open = false))
	const th = e.target.closest('th[data-sort]')
	if (!th) return
	sortTable(th)
	sorted = { path: location.pathname, column: [...document.querySelectorAll('thead th')].indexOf(th), dir: th.ariaSort }
})
`
