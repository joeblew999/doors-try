# doors-try

Trying [Doors](https://github.com/doors-dev/doors), a Go web framework where the page's state lives on the server, and
[Neui](https://github.com/doors-dev/neui), its AI agent that works the page with you. Started from
[doors-starter](https://github.com/doors-dev/doors-starter).

Pure Go: you need only [Go](https://go.dev/dl/). `go.mod` pins the Go version (its `toolchain` line) and Go fetches it
itself. The browser tests need [Google Chrome](https://www.google.com/chrome/).

```sh
go run .          # the site on http://localhost:8080 (PORT sets another port), no chat
go test ./...     # every test, the browser tests included. GitHub's CI runs exactly this
```

## The chat

The chat (a button in the page's corner) needs an AI. Say which when you start the site; the key stays in your shell:

```sh
ANTHROPIC_API_KEY=sk-ant-... go run .                                         # Claude Haiku 5.5
GENERIC_URL=http://127.0.0.1:8080/v1 GENERIC_CONTEXT=65536 PORT=8090 go run .  # a model on your machine (llama.cpp)
GENERIC_URL=https://openrouter.ai/api/v1 GENERIC_KEY=sk-or-... GENERIC_MODEL=qwen/qwen3.8-27b go run .  # OpenRouter
```

`GENERIC_URL` is any server with OpenAI's chat API. `GENERIC_MODEL` names the model, `GENERIC_KEY` is its key if it
needs one, and `GENERIC_CONTEXT` is its window in tokens. Those models work the page one step at a time, as a user
does (Neui's assistant tier), which is what small models do well. The choice is `provider()` in `main.go`.

Then ask it, on the home page: "press Add three times", "what does the counter say?", or "set the counter to 10".

The counter is marked for the AI in `segments/root/counter.go`: `neui.Space` says what that part of the page is,
`neui.Use` lets it press Add, `neui.Tool` gives it `set_counter`, and `neui.Data` tells it the number.

## Pages: GoX and plain Go

Doors pages are normally `.gox` files (HTML inside Go), with the Go made from each beside it, `.x.go`, committed.
Making that Go again needs the `gox` program, which isn't pure Go: its parser is tree-sitter (C, through cgo) and its
formatter is Rust, so even `gox gen` can't be built with Go alone (tried 2026-11-29 on gox v0.4.0). So pages changed
here are written in plain Go instead, with `h/` (`h.El("button", doors.AClick{...}, "Add")`), and their `.gox` is gone:

- plain Go: `app.go` (the page shell and the chat) and `segments/root/counter.go`
- still GoX: `components/` and the other pages in `segments/root/`. Changing one means `gox fmt` then `gox gen`, with
  gox from the [VS Code extension](https://github.com/doors-dev/vscode-gox) or
  [its releases](https://github.com/doors-dev/gox/releases). Never edit a `.x.go` by hand.

## What's where

- `main.go`: starts the server and picks the AI. `newApp()` is the whole site, which the tests serve too.
- `app.go`: the page shell: head, menu, pages, footer, chat.
- `segments/root/`: the pages (home, about) and the counter.
- `components/`: menu, footer, not-found page.
- `path/root.go`: the routes.
- `h/`: writing HTML in plain Go.
- `assets/`: the stylesheet and favicon, built into the program.
- `main_test.go`: opens the site in Chrome. Clicks Add twice and waits for 2; with an AI set, opens the chat.
  `TestAgent` asks the AI to set the counter to 10 and waits for 10; it runs only when an AI is set (skipped in CI):
  `GENERIC_URL=http://localhost:11434/v1 GENERIC_MODEL=qwen3:8b GENERIC_CONTEXT=32768 go test -run TestAgent -v`

## Versions

Doors v0.19.4, GoX v0.4.0 and Neui v0.5.0 (newest on 2026-11-29), Go 1.27.4. `go get -u ./... && go get
toolchain@latest` moves them all.
