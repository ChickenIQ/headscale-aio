package page

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/a-h/templ"
)

type demoKey struct{}

func isDemo(ctx context.Context) bool {
	return ctx.Value(demoKey{}) != nil
}

func Demo(ctx context.Context, pages map[string]templ.Component) ([]byte, error) {
	ctx = context.WithValue(ctx, demoKey{}, true)
	html := map[string]string{}
	for path, page := range pages {
		var b strings.Builder
		if err := page.Render(ctx, &b); err != nil {
			return nil, err
		}

		html[path] = b.String()
	}

	data, err := json.Marshal(html)
	if err != nil {
		return nil, err
	}

	site := strings.Replace(html["/aio/nodes"], "</head>", "<style>"+string(css)+"</style></head>", 1)
	site = strings.Replace(site, "</body>", "<script>const pages = "+string(data)+"</script>"+demoScript+"</body>", 1)
	return []byte(site), nil
}

const demoScript = `<script>
	const show = () => {
		const doc = new DOMParser().parseFromString(pages[location.hash.slice(1)] ?? pages['/aio/nodes'], 'text/html')
		document.title = doc.title
		document.body.replaceWith(doc.body)
		document.body.querySelectorAll('script').forEach(old => {
			const s = document.createElement('script')
			s.textContent = old.textContent
			old.replaceWith(s)
		})

		const title = document.querySelector('header a[href="/aio/"]')
		if (title) {
			title.style.cssText = 'display: flex; align-items: baseline; gap: 0.5rem'
			title.insertAdjacentHTML('beforeend', '<span class="badge" data-variant="secondary">DEMO</span>')
		}
		scrollTo(0, 0)
	}

	document.addEventListener('click', e => {
		const a = e.target.closest('a[href^="/aio/"]')
		if (!a) return

		e.preventDefault()
		location.hash = a.getAttribute('href') === '/aio/' ? '/aio/nodes' : a.getAttribute('href')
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
