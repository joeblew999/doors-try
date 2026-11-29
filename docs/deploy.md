# Deploying

Every Doors app is deployed the same way, the way [morning30](https://github.com/sfzorin/morning30) is served: **one
always-on container**, with **Cloudflare's proxy in front**. The container runs on [Fly](https://fly.io); it is built
and tried on your machine first with Kiri, your container engine (`docker build` runs on it).

Status on 2026-11-29: the local part is built and proven. Fly and Cloudflare are next, and every Cloudflare item
below is to be a task, so every app gets all of them.

## On your machine: done

```sh
mise run pack sfzorin/morning30   # build its image, as a server runs it (linux/amd64)
mise run up sfzorin/morning30     # run the image on http://localhost:8080, with a volume at /data
mise run down sfzorin/morning30   # stop it
```

`pack` uses the project's own `Dockerfile` when it has one, and `projects/Dockerfile` otherwise: a Go build, then the
program alone on a slim Debian, listening on `PORT` (8080), with `/data` for what it keeps.

Proven on morning30 (its own Dockerfile: 121 MB, built in 134 s) and on doors-dev's starter (the default one: 34 MB,
cloned, built and running in 32 s).

A container has no Claude Code in it, so an app's AI is off in `up`, as it would be on a server: there it needs a
real API key. Your subscription is for your own machine only ([The chat](chat.md)).

## On Fly: to do

`flyctl` is pinned in `mise.toml`. Needs `fly auth login` once, then:

- [ ] `mise run deploy <project>`: `fly deploy` of the same image, built by Kiri, with a volume for `/data`, one
      machine in the region nearest the users. Fly's settings for a project go in `projects/<owner>/<repo>/`, so
      the project's code is not touched.
- [ ] A deploy restarts the app, and Doors reloads every open page: say so in the task's output.

## Cloudflare in front: to do, all of it

How to do it, decided 2026-11-29 after checking Cloudflare's documentation. Four rules:

1. **Connect with a Cloudflare Tunnel, not a public address.** `cloudflared` runs beside the app and dials out to
   Cloudflare; a route maps the hostname to the app's port, and Cloudflare makes the DNS record. The server then has no
   public address at all, so nothing reaches it around Cloudflare, and the Cloudflare side is the same whether the
   container is on Fly, on a VPS, or on your Mac under Kiri.
2. **Lean on Cloudflare's defaults, and prove them on every deploy.** By default Cloudflare caches files by their
   extension (`.js`, `.css`, images, fonts), follows the app's own cache headers, and does not cache HTML, or
   anything sent `no-cache` or with a cookie. That is already right for a Doors app, with no rules. So the work is a
   check, not a rule: after a deploy, fetch a script twice and expect `cf-cache-status: HIT`, fetch a page and a
   `/~/` address and expect `DYNAMIC`.
3. **The settings that are left are set with `cf`, Cloudflare's own command line, from mise tasks.** `cf` is the
   Cloudflare tool across the owner's repos ([mise-cloudflare](https://github.com/joeblew999/mise-cloudflare) pins
   and drives it), with wrangler for Workers; `cloudflared` runs the tunnel. No Terraform: it can set all of this, and Cloudflare's provider is well kept, but it would
   be a second tool with a state file holding the tunnel's secret, and Fly's own Terraform provider is archived, so
   it would cover only half the deploy. `cf` has a command for each thing here: `cf tunnels create`,
   `cf tunnels token get`, `cf tunnels config update` (hostname to port), `cf dns records create`,
   `cf zero-trust access applications create`, `cf rulesets rules create` (rate limiting, script injection off).
   A task takes an app's hostname and whether it is internal or public, and is safe to run again.
   Cloudflare keeps one set of rules of each kind per domain (rate limiting, cache, configuration), shared by every
   app on it. So a task adds or updates its own named rule (`cf rulesets rules create`, `update`) and never replaces
   the set, or one app's deploy would wipe another's rules.
4. **Workers only for what a container can't do.** A Worker on the same hostname owns `/api/*`, webhooks and cached
   public pages. Not a Worker in front of everything: a Doors page re-opens its connection every 15 seconds, so each
   open tab would cost about 5,760 Worker requests a day for nothing.

The checklist, with how each is met:

- [ ] **Proxy, TLS, HTTP/3, the DNS record**: the tunnel's route for the hostname.
- [ ] **Only Cloudflare reaches the server**: the tunnel; the Fly app gets no public address.
- [ ] **Static files cached**: Cloudflare's default. Proven by the deploy check.
- [ ] **The app's pages not cached**: Cloudflare's default. Proven by the deploy check.
- [ ] **`/~/` never cached**: Cloudflare's default. Proven by the deploy check.
- [ ] **Public pages cached**: a cache rule for the paths a project says are public, when it has them. Free plan: 10 rules.
- [ ] **Script injection off** (Rocket Loader, email obfuscation): a configuration rule for the hostname.
- [ ] **Rate limiting**: the Free plan has one rule per domain, counted by IP over 10 seconds. So one rule for the
      whole domain, on form posts, not one per app.
- [ ] **WAF**: Cloudflare's free managed rules, which are on for every proxied hostname.
- [ ] **Access, for an internal tool**: an Access application and policy for the hostname, checked at the tunnel, so
      the app writes no login.
- [ ] **Turnstile** on sign-up forms: in the app's code, for an app open to the public.
- [ ] **R2** for uploads and backups of the database: in the app's settings.
- [ ] **Workers on the same hostname**: routes for `/api/*` and the like, to Workers built with charter.

## What stays true whatever is in front

- Every click goes to the one server. Cloudflare doesn't make that shorter: put the Fly region near the users.
- A restart reloads every open page, and what was held only on the server is lost.
