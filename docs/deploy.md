# Deploying

Every Doors app is deployed the same way, the way [morning30](https://github.com/sfzorin/morning30) is served: **one
always-on container**, with **Cloudflare in front**. The container is built and tried on your machine first with
Kiri, your container engine (`docker build` runs on it), and then runs on [Fly](https://fly.io).

## Status, 2026-11-29

| Part | State |
|---|---|
| Build and run any app's container locally (`pack`, `up`, `down`) | Done, proven on morning30 and doors-dev's starter |
| Cloudflare: the tunnel, the hostname's route and DNS record (`infra/`) | Done |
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
2. **Cloudflare is set up by OpenTofu, from `infra/`, run by mise.** OpenTofu is the open-source Terraform.
   `mise run infra:plan` shows exactly what would change in the Cloudflare account, and `mise run infra:apply` makes
   those changes and only those. Its state file holds the tunnel's token, so OpenTofu encrypts it with a key from
   the keychain. Fly's own Terraform provider is no longer kept up, so Fly is driven by `fly`.
3. **A check proves it from the outside**, on every deploy: `mise run deploy:check https://<hostname>`.
4. **Workers only for what a container can't do.** A Worker on the same hostname can own `/api/*`, webhooks and
   cached public pages. Not a Worker in front of everything: a Doors page re-opens its connection every 15 seconds,
   so each open tab would cost about 5,760 Worker requests a day for nothing.

## Set it up

Once on a machine, three secrets go in the keychain; `fnox.toml` names them. Two are simple:

```sh
fnox set TF_VAR_cloudflare_account_id   # the Cloudflare account's id
fnox set TF_VAR_state_passphrase        # any long random text: openssl rand -base64 36 | fnox set TF_VAR_state_passphrase
```

### The Cloudflare token

`infra/` runs with an API token of its own, and nobody makes or edits it by hand: `cf`, Cloudflare's command line,
makes it with its own browser login (`cf auth login`, once on a machine), and it goes straight into the keychain.

```sh
cf user tokens permission-groups list          # the ids of the permissions below
cf zones list --name <your domain>             # the domain's id and the account's
cf user tokens create --name "doors-try infra" --policies @policies.json   # its "value" is the token
fnox set -k DOORS_TRY_CLOUDFLARE_API_TOKEN CLOUDFLARE_API_TOKEN            # paste it, or pipe it in
```

`policies.json` allows, on the account: Cloudflare Tunnel Write, Access: Apps and Policies Write, Turnstile Sites
Write, Workers R2 Storage Write. And on the one domain: Zone Read, DNS Write, Cache Settings Write, Config Settings
Write, Zone WAF Write, Workers Routes Write. That is everything on this page and nothing else. `cf`'s login can make
a token but not list or delete one, so this is a step done once, not a task: remove an old token in Cloudflare's
dashboard.

Your domain and hostnames go in `infra/apps.auto.tfvars`, copied from `infra/apps.example.tfvars`. That file and the
state file are yours and are not committed. The state file exists on this machine only: back it up, or the tunnel
and records have to be imported again.

```sh
mise run infra:plan                          # what would change on Cloudflare
mise run infra:apply                         # make those changes
fly auth login                               # once on a machine
mise run deploy:tunnel                       # the tunnel's connector, on Fly, as doors-try-tunnel
mise run deploy doors-dev/doors-starter      # the app, on Fly, as doors-try-doors-starter
mise run deploy:check https://<hostname>     # prove it
```

An app's name on Fly is `doors-try-<the project's last folder>`, and that is its key in `infra/apps.auto.tfvars`,
which is how the tunnel finds it. `projects/fly.app.toml` is every app's Fly settings: one always-on machine in
Singapore (`sin`), 256 MB, a 1 GB volume at `/data`, and no public address. `projects/fly.tunnel.toml` is the
connector's. Each is a small machine on your Fly account, billed by Fly. A deploy restarts the app, so every open
page reloads.

To try the same thing from your machine first, `mise run up <project>` and `mise run tunnel` run the app and the
connector here under Kiri, and the app answers at its real hostname from this machine until you stop them
(`docker rm -f doors-try-tunnel`).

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
  no caching of its own files unless a rule takes the cookie off them. `infra/` has that rule: a Cache Response Rule
  for static file extensions on the apps' hostnames. The app's own cache headers still decide what is kept, so what
  Doors marks private stays uncached.
- **The plan caught a missing permission before anything changed.** Cloudflare answered 403 to the dry run of two
  rules, because the token first used could not write cache or configuration rules. Hence the token of its own
  above.
- **With the rule in, the script and stylesheet come from Cloudflare's cache** (`cf-cache-status: HIT`), carry no
  cookie, and the page still sets one.
- **The page is right by default**: `no-cache`, a cookie, `cf-cache-status: DYNAMIC`, HTTP/3 offered.

## The checklist

- [x] **Proxy, TLS, HTTP/3, the DNS record**: the tunnel's route for the hostname.
- [x] **Only Cloudflare reaches the server**: the tunnel. On Fly the app gets no public address.
- [x] **The app's pages not cached**: Cloudflare's default. Proven by `deploy:check`.
- [x] **Static files cached**: the rule in `infra/` that takes the cookie off them. Proven by `deploy:check`.
- [x] **Script injection off** (Rocket Loader, email obfuscation, which can break Doors' page script): the rule in
      `infra/` for the apps' hostnames.
- [x] **The container on Fly**: `mise run deploy <project>`, the image `pack` builds, pushed by Kiri, a volume for
      `/data`, no public address, and the tunnel's connector as a Fly app of its own (`mise run deploy:tunnel`).
- [x] **Rate limiting**: the rule in `infra/`. The Free plan has one rule per domain, counted by IP over 10 seconds,
      so it is that rule, for the apps' hostnames only: at most 300 requests in 10 seconds from one address. Every
      Doors interaction is a request, so the limit is far above a person's use and is there to stop a flood. It uses
      the domain's one free rule: a limit for anything else on the domain goes in the same rule set, in `infra/`.
- [ ] **Public pages cached**: a cache rule for the paths a project says are public, when it has them.
- [ ] **Access, for an internal tool**: an Access application and policy for the hostname, so the app writes no login.
- [ ] **Turnstile** on sign-up forms: a widget from `infra/`, checked in the app's code.
- [ ] **R2** for uploads and backups of the database: a bucket from `infra/`, used from the app's settings.
- [ ] **Workers on the same hostname**: routes for `/api/*` and the like, to Workers built with charter.

Cloudflare keeps one set of rules of each kind per domain, shared by everything on it. `infra/` owns the sets it
creates: a rule added to one of them in the dashboard is removed by the next apply. Put it in `infra/` instead.

Not for a container: D1, KV and Queues are made for Workers. An app here keeps its data in SQLite on the volume, or
in Postgres.

## What stays true whatever is in front

- Every click goes to the one server. Cloudflare doesn't make that shorter: put the Fly region near the users.
- A restart reloads every open page, and what was held only on the server is lost.
