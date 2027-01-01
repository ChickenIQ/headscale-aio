package main

import (
	"encoding/json"
	"strings"

	g "maragu.dev/gomponents"
	h "maragu.dev/gomponents/html"
)

var views = [][2]string{
	{"admin", "Admin"},
	{"member", "Member"},
	{"viewer", "Viewer"},
}

var screens = [][2]string{
	{"/aio/nodes", "Home"},
	{"/aio/login", "Log In"},
	{"/aio/setup", "Set Up"},
	{"/aio/error", "Not Found"},
	{"/aio/ssh-check/demo", "Allow SSH"},
	{"/aio/register/demo", "Add Device"},
	{"/aio/unavailable", "Unavailable"},
	{"/aio/nodes", "Fresh Install"},
	{"/aio/nodes/2/ssh", "SSH Terminal"},
	{"/aio/recovery", "Recovery Mode"},
}

func head(base string) g.Node {
	data, _ := json.Marshal(replies)
	return g.Group{
		h.Base(h.Href(base)),
		h.StyleEl(g.Raw("[data-server-url] { display: none; }")),
		h.Script(g.Raw("const replies = " + string(data) + "\n" + headScript)),
	}
}

func menu(site, path string) g.Node {
	role, fresh := strings.CutSuffix(site, "-fresh")
	return h.Details(h.Name("filter"), h.Class("fixed bottom-4 left-4 z-30"),
		h.Summary(h.Class("btn list-none shadow-lg"), h.Data("variant", "secondary"), h.Data("size", "sm"), g.Text("Demo")),
		h.Div(h.Class("absolute bottom-full left-0 mb-1 grid min-w-44 gap-0.5 rounded-2xl border-2 bg-popover p-1 shadow-lg"),
			h.P(h.Class("px-2 py-1.5 text-xs text-muted-foreground"), g.Text("View As")),
			g.Map(views, func(v [2]string) g.Node {
				return menuLink("../"+v[0]+site[len(role):]+path, v[1], role == v[0])
			}),
			h.Hr(h.Class("-mx-1 my-1")),
			h.P(h.Class("px-2 py-1.5 text-xs text-muted-foreground"), g.Text("Screens")),
			g.Map(screens, func(s [2]string) g.Node {
				switch s[1] {
				case "Home":
					return menuLink("../"+role+s[0], s[1], !fresh && path == s[0])
				case "Fresh Install":
					return menuLink("../"+role+"-fresh"+s[0], s[1], fresh && path == s[0])
				default:
					return menuLink(s[0], s[1], path == s[0])
				}
			}),
		),
	)
}

func menuLink(href, label string, current bool) g.Node {
	class := "rounded-md px-2 py-1 text-sm whitespace-nowrap text-muted-foreground hover:bg-accent/50 hover:text-foreground"
	if current {
		class = "rounded-md px-2 py-1 text-sm whitespace-nowrap bg-accent font-medium"
	}

	return h.A(h.Href(href), h.Class(class), h.Data("turbo", "false"), g.Text(label))
}

const headScript = `
const base = new URL('aio/', document.baseURI).href
const realFetch = window.fetch
let answerSSH

const redirect = async to => Object.defineProperty(await realFetch(base + to + '/'), 'redirected', { value: true })
const stream = (name, status = 200, done = location.href) => new Response(replies[name].replace('href=""', 'href="' + done + '"'), { status, headers: { 'Content-Type': 'text/vnd.turbo-stream.html' } })

window.fetch = async (input, init = {}) => {
	const { body } = init
	const method = (init.method ?? 'GET').toUpperCase()
	const url = new URL(input, document.baseURI).href
	if (url.endsWith('.wasm')) return new Response()
	if (method === 'GET') return realFetch(input, init)

	const path = url.slice(base.length).replace(/\/$/, '')
	const post = method === 'POST'
	if (path.startsWith('ssh-check/')) answerSSH?.(post)
	if (body?.get('name') === '') return stream('invalid', 422)
	if (/^(config|recovery)/.test(path)) return stream('restarting')
	if (path === 'keys') return stream('key')
	if (path === 'api-keys') return stream('api-key')
	if (path === 'setup') return stream('token', 200, base + 'nodes/')
	if (/^users$|\/token$/.test(path) || (path.endsWith('/repair') && body?.get('role'))) return stream('token')
	if (/^(login|ssh-check)/.test(path)) return redirect('nodes')
	if (path === 'logout') return redirect('login')
	if (path.startsWith('register/')) return redirect(post && !base.endsWith('-fresh/aio/') ? 'nodes/1' : 'nodes')

	const here = location.pathname.slice(new URL(base).pathname.length).replace(/\/$/, '')
	if (method === 'DELETE' && here === path) return redirect(path.replace('api-', '').replace(/\/[^/]*$/, ''))
	return redirect(here)
}

Object.defineProperty(window, 'Go', { get: () => class { run() {} }, set() {} })
WebAssembly.instantiateStreaming = async () => ({})
window.startNode = async () => {}
window.startSSH = ({ write, banner, done }) => {
	let bash, job = new AbortController(), env = { PWD: '/home/user' }, line = ''

	const prompt = () => {
		line = ''
		write('\x1b[32muser@localhost\x1b[0m:' + env.PWD.replace('/home/user', '~') + '$ ')
	}

	const run = async cmd => {
		if (cmd === 'exit') return done('')
		job = new AbortController()
		const result = await bash.exec(cmd, { cwd: env.PWD, env, signal: job.signal })
		job = null
		env = { PWD: env.PWD, ...result.env }
		write((result.stdout + result.stderr).replace(/\r?\n/g, '\r\n'))
		prompt()
	}

	const start = async () => {
		const { Bash } = await import('https://esm.sh/just-bash@3.6.5')
		bash = new Bash()
		job = null
		prompt()
	}

	answerSSH = ok => ok ? start().catch(() => done('The demo shell could not be loaded.')) : done('Access denied.')
	setTimeout(() => banner('/auth/demo'))

	return {
		resize() {},
		input(data) {
			if (data.startsWith('\x1b')) return
			for (const c of data) {
				if (job) {
					if (c === '\x03') job.abort()
					continue
				}

				switch (c) {
					case '\r':
						write('\r\n')
						run(line.trim())
						break
					case '\x03':
						write('^C\r\n')
						prompt()
						break
					case '\x04':
						if (!line) done('')
						break
					case '\x7f':
						if (line) write('\b \b')
						line = line.slice(0, -1)
						break
					default:
						if (c < ' ') break
						line += c
						write(c)
				}
			}
		},
	}
}
`
