# doors-try

Trying [Doors](https://github.com/doors-dev/doors), a Go web framework where the page's state lives on the server, and
later [Neui](https://github.com/doors-dev/neui), its AI agent inside the page. Started from
[doors-starter](https://github.com/doors-dev/doors-starter).

Pure Go: you need only [Go](https://go.dev/dl/). `go.mod` pins the Go version (its `toolchain` line) and Go fetches it
itself. The browser test needs [Google Chrome](https://www.google.com/chrome/).

```sh
go run .          # the site on http://localhost:8080 (PORT sets another port)
go test ./...     # every test, the browser test included. GitHub's CI runs exactly this
```

## Pages are GoX

Each page is a `.gox` file (HTML inside Go) with the Go made from it beside it, `.x.go`, committed. Running and testing
use only the `.x.go`, so they need nothing but Go.

Changing a `.gox` file needs the `gox` program to make its `.x.go` again: `gox fmt` then `gox gen`. It comes with
the [VS Code extension](https://github.com/doors-dev/vscode-gox), or as a binary from
[gox's releases](https://github.com/doors-dev/gox/releases). It isn't pure Go (its formatter is Rust), so it is not
pinned in this repo. Never edit a `.x.go` by hand.

## What's where

- `main.go`: starts the server. `newApp()` is the whole site, which the test serves too.
- `app.gox`: the page shell: head, menu, routes, footer.
- `segments/root/`: the pages (home, about) and the counter.
- `components/`: menu, footer, not-found page.
- `path/root.go`: the routes.
- `assets/`: the stylesheet and favicon, built into the program.
- `main_test.go`: opens the site in Chrome, clicks Add twice, and waits for the page to say 2.

## Versions

Doors v0.19.4 and GoX v0.4.0 (newest on 2026-11-29), Go 1.27.4. `go get -u ./... && go get toolchain@latest` moves
them all.
