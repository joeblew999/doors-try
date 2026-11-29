# Tasks

All in `mise.toml`, each one line. A `<project>` is `owner/repo`, then the app's folder when it isn't the repo's root.
Projects live in `$SRC`, which is `<GOPATH>/src/github.com`.

| Task | What it does | Needs first |
|---|---|---|
| `mise run load <project>` | `git clone` into `$SRC/<owner>/<repo>`, unless it is there already | |
| `mise run gen <project>` | `gox gen`, with the gox version the project's `go.mod` requires. mise installs that release and the task runs its `gox` file directly, as gox's older releases (v0.1.x) ship it not marked executable | `load` |
| `mise run build <project>` | Builds the app, to check it builds | `gen` |
| `mise run run <project>` | Runs the app, started with `claudecode` and the project's settings (`projects/*.env`), so its AI runs on Claude Code | `gen`, `claudecode` |
| `mise run dev <project>` | `run` under `mise watch`: again on each saved `.gox`, `.go` or web file, but not the generated `.x.go` | `load` |
| `mise run pack <project>` | Builds the project's container image for a server (linux/amd64), with its own `Dockerfile` or `projects/Dockerfile` | `gen` |
| `mise run up <project>` | Runs that image on http://localhost:8080, with a volume at `/data` | `pack` |
| `mise run down <project>` | Stops that container | |
| `mise run cloudflare:login` | This repo's own cf login, once on a machine: a link and a code to approve. No token is made | |
| `mise run cloudflare` | Shows what Cloudflare has for the apps: hostnames, DNS records, rules. Exits 1 if something is out of line | `cloudflare:login`, once |
| `mise run cloudflare:add <app> <hostname>` | Puts an app at a hostname: the tunnel's route, the DNS record, the rules. `-n` first only shows | `cloudflare:login`, once |
| `mise run cloudflare:remove <hostname>` | Takes a hostname off again. `-n` first only shows | `cloudflare:login`, once |
| `mise run tunnel` | Runs the tunnel's connector here, so containers `up` started answer at their real hostnames | |
| `mise run deploy:tunnel` | Runs the tunnel's connector on Fly, as `doors-try-tunnel`, with the tunnel's token from `cf` | `cloudflare:add`, once |
| `mise run deploy <project>` | Runs the project's container on Fly, as `doors-try-<app>`: one machine, a volume, no public address | `pack` |
| `mise run deploy:check <address>` | Proves the page is not cached and its scripts and styles are | |
| `mise run list` | The projects in `$SRC` whose `go.mod` requires a doors-dev module | |
| `mise run unload <project>` | Removes the clone, unless it has changes or commits not pushed | |
| `mise run claudecode` | Builds `cmd/claudecode` into `.bin/`, when its source changed | |
| `mise run check` | This repo's Go: `go vet` and the tests | |

"Needs first" is the task's `depends`: mise runs those before it.

`mise watch` prints `killed by SIGTERM` and `task failed` each time it restarts the app. That is the old run being
stopped, not an error.
