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

The account's domains are on the Free plan, which has everything here. Each item becomes part of one task,
`mise run cloudflare <project> <hostname>`, so no app is deployed without them.

- [ ] **Proxy and TLS.** A proxied DNS record for the hostname, pointing at the Fly app; HTTPS and HTTP/3 on.
- [ ] **Cache the static files.** Doors gives scripts, styles and images content-hashed addresses with long cache
      lifetimes; a cache rule makes sure Cloudflare keeps them at the edge.
- [ ] **Never cache or buffer `/~/`.** Those paths carry each open page's live connection to the server. A rule
      bypasses the cache for them.
- [ ] **Don't cache the app's pages.** They are live and personal, and Doors sends them `no-cache`. No rule may
      override that.
- [ ] **Cache public pages.** Landing and other public pages served by plain Go handlers outside the Doors app, when
      a project has them, marked cacheable by the project and kept by a rule.
- [ ] **Script injection off.** Rocket Loader and email obfuscation rewrite pages and can break Doors' page script
      and its content security policy.
- [ ] **Rate limiting.** Doors has none of its own. A rule on sign-in and form posts.
- [ ] **WAF and bot rules.** Cloudflare's managed rules, on.
- [ ] **Only Cloudflare reaches the server.** A Cloudflare Tunnel, or Fly's private address, so the app can't be
      reached around the proxy.
- [ ] **Access, for an internal tool.** Cloudflare's sign-in in front of the whole app, so the app writes no login.
- [ ] **Turnstile** on sign-up forms, for an app open to the public.
- [ ] **R2** for uploads and for backups of the app's database.
- [ ] **Workers on the same hostname.** A Worker owns the paths a Doors app has no answer for: a public API,
      webhooks, cached public pages. The Doors app keeps the rest.

Not for a container: D1, KV and Queues are made for Workers. An app here keeps its data in SQLite on the volume, or
in Postgres.

## What stays true whatever is in front

- Every click goes to the one server. Cloudflare doesn't make that shorter: put the Fly region near the users.
- A restart reloads every open page, and what was held only on the server is lost.
