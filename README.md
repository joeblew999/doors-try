# doors-try

A workbench for developing any project built on [doors-dev](https://github.com/doors-dev)'s stack: Doors, GoX and
Neui. Each project is its own GitHub repo, cloned where all your repos live, the Go workspace
(`<GOPATH>/src/github.com/<owner>/<repo>`). You need [mise](https://mise.jdx.dev); it installs the rest.

```sh
mise run dev doors-dev/doors-starter      # clone it if needed, run it, and again each time you save
mise run list                             # the Doors projects in your Go workspace
mise run unload doors-dev/doors-starter   # remove the clone, unless something in it is not pushed
```

A project is `owner/repo`, then the app's folder when it isn't the repo's root. `dev` is `load` (git clone), then
`gen` (gox gen, with the gox version the project's go.mod requires), then `run` (go run), under `mise watch`: save a
`.gox`, `.go` or web file and the app is generated, built and restarted, and an open page shows the change by itself,
about 3 s later.

A Neui app gets its chat on your Claude subscription through Claude Code, with no change to its code:
`run` starts it with [neui-claudecode](https://github.com/joeblew999/neui-claudecode), which serves Claude Code as an
OpenAI-style server and points the app's `GENERIC_URL` at it. For your own use only. A provider you set yourself
(`ANTHROPIC_API_KEY`, `GENERIC_URL`, ...) wins.

```sh
mise run dev doors-dev/neui/examples/business-systems/backoffice   # Neui's demo, as published: http://localhost:8095
```

## This repo's own app

The Doors starter with Neui's chat on the counter: `mise run dev joeblew999/doors-try`, on http://localhost:8080.
`mise run test` runs its test, `mise run check` what CI runs.

## The chat

The chat (a button in the page's corner) talks to Claude Haiku 5.5, one of two ways:

- **Your Claude subscription, through [Claude Code](https://code.claude.com).** If `claude` is installed and signed
  in, each chat turn runs `claude -p` on this machine
  ([neui-claudecode](https://github.com/joeblew999/neui-claudecode)). There's nothing to set up and no API key.
  Anthropic allows a subscription only for your own use, so the site listens on this machine only (127.0.0.1). Don't
  serve it to other people this way.
- **An API key.** `fnox set ANTHROPIC_API_KEY` puts one in the keychain once per machine, and `mise run dev` and
  `mise run test` take it from there (`fnox.toml`). With a key set, it is used instead of Claude Code.

With neither, the site runs with no chat and `TestAgent` is skipped, as in CI.

Then ask it, on the home page: "press Add three times", "what does the counter say?", or "set the counter to 10".

The counter is marked for the AI in `segments/root/counter.gox`: `neui.Space` says what that part of the page is,
`neui.Use` lets it press Add, `neui.Tool` gives it `set_counter`, and `neui.Data` tells it the number.

## Pages

Pages are `.gox` files (HTML inside Go). `gox gen` makes the Go for each, the `.x.go` beside it, which is committed so
`go build` needs no gox. Never edit a `.x.go` by hand: change the `.gox` and `mise run dev` regenerates it; `mise run check` (and
CI) fails if they don't match. Editors: the [GoX extension for VS Code](https://github.com/doors-dev/vscode-gox).

## Tests

Doors and Neui test themselves, so this repo tests only what it adds: the counter's markers for the AI and
the Claude Code provider. That is one test, `TestAgent`, written as [doors-skill](https://github.com/doors-dev/doors-skill)'s
testing guide says: a real app, a real browser, the user's actions, and a wait for what the page shows.

For Claude Code, install doors-skill once (`./install.sh claude` in its clone) and use `/doors` for any change here.

## What's where

- `main.go`: starts the server and picks the AI (`provider()`). `newApp()` is the whole site, which the tests serve too.
- `app.gox`: the page shell: head, menu, pages, footer, chat.
- `segments/root/`: the pages (home, about) and the counter.
- `components/`: menu, footer, not-found page.
- `path/root.go`: the routes.
- `assets/`: the stylesheet and favicon, built into the program.
- `main_test.go`: `TestAgent` opens the site in Rod's Chromium (downloaded on first use), asks Claude in the chat to
  set the counter to 10, and waits for `#count` to show 10, about 12 s through Claude Code.
- `mise.toml`, `mise.lock`: the workbench's tasks and the tools. `fnox.toml`: the one secret.

## Versions

Doors v0.19.4, GoX v0.4.0 and Neui v0.5.0 in `go.mod`; Go 1.27.4, gox 0.4.0, fnox 1.50.0 and watchexec 2.5.1 in `mise.toml`. All the
newest on 2026-11-29.
