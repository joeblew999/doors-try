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
with [neui-claudecode](https://github.com/joeblew999/neui-claudecode), which serves Claude Code as an OpenAI-style
server and points the app's `GENERIC_URL` at it. For your own use only. A provider you set yourself
(`ANTHROPIC_API_KEY`, `GENERIC_URL`, ...) wins.

For Claude Code, [doors-skill](https://github.com/doors-dev/doors-skill) (`/doors`) knows Doors and GoX.
