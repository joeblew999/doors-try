# Deploying

Every Doors app is deployed the same way, the way [morning30](https://github.com/sfzorin/morning30) is served: **one
always-on container**, with **Cloudflare in front**. The container is built and tried on your machine first with
Kiri, your container engine (`docker build` runs on it), and then runs on [Fly](https://fly.io).

## Status, 2026-11-29

| Part | State |
|---|---|
| Build and run any app's container locally (`pack`, `up`, `down`) | Done, proven on morning30 and doors-dev's starter |
| Cloudflare: the tunnel, the hostname's route and DNS record (`cloudflare:add`) | Done |
| The container on Fly (`deploy`, `deploy:tunnel`) | Done: doors-dev's starter answers at its real hostname, through Cloudflare, from Fly in Singapore, in about 0.1 s. Neither Fly app has a public address |
| Cloudflare: rate limiting | Done: one rule for the apps' hostnames |
| Cloudflare: static files cached, script injection off | Done: two rules for the apps' hostnames |
| The deploy check (`deploy:check`) | Done, and it passes: the page not cached, its script and stylesheet from Cloudflare's cache |
| Access, Turnstile, R2, Workers on the same hostname | To do, below |

## How it fits together

1. **A Cloudflare Tunnel, not a public address.** `cloudflared` runs beside the apps and dials out to Cloudflare. One
   tunnel serves every app: a route maps each hostname to `http://<app>.internal:8080`, which is the app's address
   on Fly's private network, and on your machine the name `up` gives its container. So nothing reaches an app
   around Cloudflare, and the Cloudflare side is the same wherever the container runs.
2. **Cloudflare is set up with `cf`, Cloudflare's own command line, on this repo's own cf login.** The login is a
   named profile made once on a machine by cf's device login (a link and a code to approve on any device), with only
   the scopes this needs. No API token is made, and nothing is kept in a keychain or a file: cf holds its own login,
   as in [mise-cloudflare](https://github.com/joeblew999/mise-cloudflare). `cmd/cloudflare` drives it.
   **Cloudflare is the only record**: the tunnel's routes say which hostname is which app, and the DNS records and
   rules follow from them. There is no state file. Every command first reads what is there, changes only what
   differs, and `-n` shows the changes without making them.
3. **A check proves it from the outside**, on every deploy: `mise run deploy:check https://<hostname>`.
4. **Workers only for what a container can't do.** A Worker on the same hostname can own `/api/*`, webhooks and
   cached public pages. Not a Worker in front of everything: a Doors page re-opens its connection every 15 seconds,
   so each open tab would cost about 5,760 Worker requests a day for nothing.

## Set it up

```sh
mise run cloudflare:login                    # once on a machine: approve the link it prints. No token to make
fly auth login                               # once on a machine

mise run deploy:tunnel                       # once: the tunnel's connector, on Fly, as doors-try-tunnel
mise run deploy doors-dev/doors-starter      # the app, on Fly, as doors-try-doors-starter
mise run cloudflare:add -n doors-try-doors-starter app.example.com   # what Cloudflare would get
mise run cloudflare:add doors-try-doors-starter app.example.com      # the route, the DNS record, the rules
mise run deploy:check https://app.example.com                        # prove it
```

`mise run cloudflare` shows what Cloudflare has at any time, and exits 1 if something is out of line.
`mise run cloudflare:remove app.example.com` takes a hostname off again.

An app's name on Fly is `doors-try-<the project's last folder>`, and the tunnel reaches it by that name.
`projects/fly.app.toml` is every app's Fly settings: one always-on machine in Singapore (`sin`), 256 MB, a 1 GB
volume at `/data`, and no public address. `projects/fly.tunnel.toml` is the connector's; its token comes from
Cloudflare through `cf` when it is deployed and is kept only as a Fly secret. Each is a small machine on your Fly
account, billed by Fly. A deploy restarts the app, so every open page reloads.

To try the same thing from your machine first, `mise run up <project>` and `mise run tunnel` run the app and the
connector here under Kiri, and the app answers at its real hostname from this machine until you stop them
(`docker rm -f doors-try-tunnel`).

The cf login asks for these scopes and no others: read the account, the user and the domains; read and write
tunnels, DNS records, cache settings, configuration settings and rate limiting.

## On your machine

`pack` builds a project's image as a server runs it (linux/amd64), with the project's own `Dockerfile` when it has
one and `projects/Dockerfile` otherwise: a Go build, then the program alone on a slim Debian, listening on `PORT`
(8080), with `/data` for what it keeps. `up` runs it on http://localhost:8080; `down` stops it.

Proven on morning30 (its own Dockerfile: 121 MB, built in 134 s) and on doors-dev's starter (the default one: 34 MB,
cloned, built and running in 32 s).

A container has no Claude Code in it, so an app's AI is off, as on a server: there it needs a real API key. Your
subscription is for your own machine only ([The chat](chat.md)).

## What was found

- **Doors puts its session cookie on every response, scripts and stylesheets too, and Cloudflare caches nothing that
  sets a cookie.** Measured: `cf-cache-status: BYPASS` on every static file, on the starter here and on
  morning30.com, though Doors sends them `public, max-age=31536000, immutable`. So a Doors app behind Cloudflare gets
  no caching of its own files unless a rule takes the cookie off them. `cloudflare:add` sets that rule: a Cache Response Rule
  for static file extensions on the apps' hostnames. The app's own cache headers still decide what is kept, so what
  Doors marks private stays uncached.
- **OpenTofu was tried for this and taken out.** It set everything up correctly, but it cannot use cf's login: it
  needs an API token handed to it and a key for its state file, so two secrets in a keychain. Driving cf on the
  repo's own login needs neither.
- **With the rule in, the script and stylesheet come from Cloudflare's cache** (`cf-cache-status: HIT`), carry no
  cookie, and the page still sets one.
- **The page is right by default**: `no-cache`, a cookie, `cf-cache-status: DYNAMIC`, HTTP/3 offered.

## The checklist

- [x] **Proxy, TLS, HTTP/3, the DNS record**: the tunnel's route for the hostname.
- [x] **Only Cloudflare reaches the server**: the tunnel. On Fly the app gets no public address.
- [x] **The app's pages not cached**: Cloudflare's default. Proven by `deploy:check`.
- [x] **Static files cached**: the rule that takes the cookie off them. Proven by `deploy:check`.
- [x] **Script injection off** (Rocket Loader, email obfuscation, which can break Doors' page script): a rule for
      the apps' hostnames.
- [x] **The container on Fly**: `mise run deploy <project>`, the image `pack` builds, pushed by Kiri, a volume for
      `/data`, no public address, and the tunnel's connector as a Fly app of its own (`mise run deploy:tunnel`).
- [x] **Rate limiting**: one rule. The Free plan has one rule per domain, counted by IP over 10 seconds,
      so it is that rule, for the apps' hostnames only: at most 300 requests in 10 seconds from one address. Every
      Doors interaction is a request, so the limit is far above a person's use and is there to stop a flood. It uses
      the domain's one free rule: a limit for anything else on the domain goes in the same rule set, beside it.
- [ ] **Public pages cached**: a cache rule for the paths a project says are public, when it has them.
- [ ] **Access, for an internal tool**: an Access application and policy for the hostname, so the app writes no login.
- [ ] **Turnstile** on sign-up forms: a widget made with cf, checked in the app's code.
- [ ] **R2** for uploads and backups of the database: a bucket made with cf, used from the app's settings.
- [ ] **Workers on the same hostname**: routes for `/api/*` and the like, to Workers built with charter.

Cloudflare keeps one set of rules of each kind per domain, shared by everything on it. `cloudflare:add` changes
only its own rule in each set, found by its name (`doors_try_...`), and leaves every other rule as it is and where it
is.

Not for a container: D1, KV and Queues are made for Workers. An app here keeps its data in SQLite on the volume, or
in Postgres.

## What stays true whatever is in front

- Every click goes to the one server. Cloudflare doesn't make that shorter: put the Fly region near the users.
- A restart reloads every open page, and what was held only on the server is lost.
