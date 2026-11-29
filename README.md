# doors-try

A workbench for developing any project built on [doors-dev](https://github.com/doors-dev)'s stack: Doors, GoX and
Neui. Each project is its own GitHub repo, cloned where all your repos live, the Go workspace
(`<GOPATH>/src/github.com/<owner>/<repo>`). You need [mise](https://mise.jdx.dev); it installs the rest.

```sh
mise run dev doors-dev/doors-starter                               # clone if needed, run, and again each time you save
mise run dev doors-dev/neui/examples/business-systems/backoffice   # an app in a folder of a repo
mise run list                                                      # the Doors projects in your Go workspace
mise run unload doors-dev/doors-starter                            # remove the clone, unless something is unpushed
```

A project is `owner/repo`, then the app's folder when it isn't the repo's root. The tasks, in `mise.toml`, each need
the one before (`depends`):

- `load`: `git clone`, unless the project is there already.
- `gen`: `gox gen`, with the gox version the project's `go.mod` requires.
- `run`: `go run`. `build` builds instead, to check it builds.
- `dev`: `run` under `mise watch`. Save a `.gox`, `.go` or web file and the app is generated, built and restarted, and
  an open page shows the change by itself, about 3 s later.

A Neui app gets its chat on your Claude subscription through Claude Code, with no change to its code: `run` starts it
with `claudecode` (built from `cmd/claudecode` by the `claudecode` task), which serves Claude Code (`claude -p`) as an
OpenAI-style server on a free port and points the app's `GENERIC_URL` at it. For your own use only: it listens on
127.0.0.1. A provider you set yourself (`ANTHROPIC_API_KEY`, `GENERIC_URL`, ...) wins. Each chat keeps one `claude` running
between turns and sends it only what is new, so a turn costs only the model's own time, about 1.5 s with Haiku, and
the conversation stays cached. The `claudecode` package is
also a Neui provider an app can use directly: `claudecode.New("haiku", claude.Haiku55)`.

`mise run check` vets and tests this repo's Go; the tests that ask Claude Code for real are skipped in CI.

For Claude Code, [doors-skill](https://github.com/doors-dev/doors-skill) (`/doors`) knows Doors and GoX.
