# doors-try

Trying [Doors](https://github.com/doors-dev/doors), a Go web framework where the page's state lives on the server, and
[Neui](https://github.com/doors-dev/neui), its AI agent that works the page with you, with Claude. Started from
[doors-starter](https://github.com/doors-dev/doors-starter).

You need [mise](https://mise.jdx.dev). It installs the rest at the versions `mise.toml` pins: Go, [gox](https://github.com/doors-dev/gox) and
[fnox](https://github.com/jdx/fnox).

```sh
mise install
pitchfork start site   # the site on http://localhost:8080
mise run test          # TestAgent: Claude sets the counter from the chat, in a browser
mise run check         # every .x.go matches its .gox, everything formatted, go vet clean
mise run gen           # after changing a .gox: format it and make its .x.go again
```

With `eval "$(pitchfork activate zsh)"` in `~/.zshrc`, the site starts by itself when you `cd` here and stops when you
leave (`pitchfork.toml`), and restarts when a page changes. `pitchfork logs site` shows its output.

GitHub's CI runs `mise run check`, nothing else: the one test needs Claude, which CI doesn't have.

## The chat

The chat (a button in the page's corner) talks to Claude Haiku 5.5, one of two ways:

- **Your Claude subscription, through [Claude Code](https://code.claude.com).** If `claude` is installed and signed
  in, each chat turn runs `claude -p` on this machine
  ([neui-claudecode](https://github.com/joeblew999/neui-claudecode)). There's nothing to set up and no API key.
  Anthropic allows a subscription only for your own use, so the site listens on this machine only (127.0.0.1). Don't
  serve it to other people this way.
- **An API key.** `fnox set ANTHROPIC_API_KEY` puts one in the keychain once per machine, and the site (pitchfork) and
  `mise run test` take it from there (`fnox.toml`). With a key set, it is used instead of Claude Code.

With neither, the site runs with no chat and `TestAgent` is skipped, as in CI.

Then ask it, on the home page: "press Add three times", "what does the counter say?", or "set the counter to 10".

The counter is marked for the AI in `segments/root/counter.gox`: `neui.Space` says what that part of the page is,
`neui.Use` lets it press Add, `neui.Tool` gives it `set_counter`, and `neui.Data` tells it the number.

## Pages

Pages are `.gox` files (HTML inside Go). `gox gen` makes the Go for each, the `.x.go` beside it, which is committed so
`go build` needs no gox. Never edit a `.x.go` by hand: change the `.gox` and run `mise run gen`; `mise run check` (and
CI) fails if they don't match. Editors: the [GoX extension for VS Code](https://github.com/doors-dev/vscode-gox).

## More projects

- [neui-backoffice](https://github.com/joeblew999/neui-backoffice): Neui's own demo, a shop admin app, which shows
  what Neui is for far better than a counter. Same setup: `cd` in and it runs, on http://localhost:8095.
- [neui-claudecode](https://github.com/joeblew999/neui-claudecode): the chat on Claude Code, used by both.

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
- `mise.toml`, `mise.lock`: the tools and tasks. `pitchfork.toml`: runs the site. `fnox.toml`: the one secret.

## Versions

Doors v0.19.4, GoX v0.4.0 and Neui v0.5.0 in `go.mod`; Go 1.27.4, gox 0.4.0, fnox 1.50.0 and pitchfork 2.36.0 in `mise.toml`. All the
newest on 2026-11-29.
