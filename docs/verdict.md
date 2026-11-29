# Verdict: can doors-dev's stack build everything a web app needs?

Decided 2026-11-29, on Doors v0.19.4, GoX v0.4.0 and Neui v0.5.0.

**No, not everything. It builds the interactive pages of a web app very well, and leaves most of the rest to plain
Go. It cannot run on Cloudflare Workers or any serverless platform, and one person writes all of it.**

It is a good base for an internal tool or back office with signed-in users, on an always-on server. It is not a base
for a public content site, anything that must run on Workers, or a product that needs a public API first.

## What this rests on

- **Run in this workbench:** doors-dev's starter, Neui's back office example and the tutorial's lesson 9 app (search
  from SQLite, a routed page, charts). All ran unchanged. A saved `.gox` showed in an open page about 3 seconds later.
- **Read, not run:** all of doors-dev's own documentation (the 24 reference files of doors-skill, Doors' and GoX's
  READMEs and release notes, Neui's docs), the source where the docs were unclear, doors-caddy, and each repo's
  history, issues and releases on GitHub.
- **Not measured:** memory per open page (doors-dev says 100 to 500 KB), behaviour under load, behaviour behind a
  CDN.

## Need by need

| A web app needs | Doors | Notes |
|---|---|---|
| Pages and routing | Built in, good | Typed routes that decode and encode URLs, params, query, 404, nested layouts. A redirect from a page is done by script, not an HTTP 3xx; real redirects go in middleware |
| Interactivity with no JavaScript written | Built in, good | Events run Go handlers, parts of the page update, the server can push to open pages. Every interaction is a round trip to the server. No keyed lists: adding and removing list items is managed by hand |
| Sessions and per-tab state | Built in | In the server's memory only; no shared session store |
| Scripts, styles, files | Built in | esbuild is inside the binary: TypeScript, modules, hashed caching, private per-user file URLs, React as an island. Tailwind and npm bundles are built outside |
| First load and SEO basics | Partly | Server-rendered HTML, title, meta and status. Pages are sent `no-cache`, so a CDN can't cache them, and a crawler creates a server session per page it fetches |
| Forms | Partly | Submit and uploads (8 MB by default) are built in. Validation and showing field errors are yours. Forms don't work with JavaScript off |
| Security | Partly | Output is escaped, a handler exists only for the page that rendered it, CSP without unsafe-inline. `javascript:` URLs in a user-supplied link are not filtered, and there is no rate limiting |
| Sign-in, OAuth, roles | Yours | Doors gives the session and a documented pattern, no API. The tutorial's last lessons build a login |
| Database | Yours | Plain Go: query where you render. No ORM, migrations or caching |
| A public JSON API (mobile, partners, webhooks) | Yours | Doors has none by design. You mount your own handlers beside it |
| Translations and locale | Yours | Only the browser's language and time zone are provided |
| Background jobs | Yours | Goroutines can push to open pages, but nothing is queued, retried or kept across a restart |
| Logs, metrics, tracing | Yours | A logger and two counters. A render that fails leaves the old content on the page and only logs |
| Tests | Yours | Guidance and a harness to copy; anything reactive is tested through a real browser |
| The AI in the app (Neui) | Built in, very new | See below |

## The limits that don't move

- **An always-on server with sticky sessions.** Every open page is live state in one Go process. Cloudflare Workers,
  Lambda and scale-to-zero are ruled out by the design (their docs don't say so; the source does).
- **A restart reloads every open page.** A crash, or a deploy that isn't drained, drops whatever was held on the
  server: unsaved form input, a wizard's progress. The URL, cookies and the database survive. A handler that panics
  ends that page too.
- **Scaling out is by hand.** One process per upstream, routed by doors-dev's own Caddy plugin, which has had no
  commit since August 2026 and whose README example no longer matches the API.

## The risks

- **One person writes all of it**: the framework, the template language, its language server and editor plugins, the
  Caddy plugin and Neui. Doors has 122 stars and two outside issues ever; both were answered within a day.
- **It changes under you.** Six of the last eight minor releases break something, about one a month. GoX v0.4.0 made
  existing template files fail to compile. doors-dev's own starter and tutorial are still on the versions before.
  Their README says: "Breaking changes are still happening."
- **Neui is 25 days old.** One of its twelve listed examples exists, and it has one hard-coded user, so nothing shows
  per-user permissions working. Nothing asks for confirmation before the AI calls a destructive tool unless you write
  it. Its docs say nothing on audit logs, spend limits or prompt injection. A question the AI works the pages for
  costs one model call per step (8 to 9 for "how many customers do we have?").

## What is good

- The whole loop from a click to an updated page is typed Go, with no API layer and no client state to keep in step.
- Operations are thought through: drain mode, bounded queues, timeouts, and a recovery path when a page's server is
  gone. Transport is plain HTTP, no WebSockets.
- Thorough docs, a large test suite, Apache-2.0 and MIT with nothing closed, and every breaking change comes with a
  table of old to new.

## What to do with this

To take it further, build one real internal tool on it, with sign-in, a database and validated forms: those are the
parts Doors leaves to you, and where its cost will show. Pin Doors, GoX and the gox program together, and expect to
spend time on each upgrade.
