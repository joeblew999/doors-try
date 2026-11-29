# Getting started

You need [mise](https://mise.jdx.dev) and git. For a Neui app's chat you also need
[Claude Code](https://code.claude.com), signed in.

```sh
git clone https://github.com/joeblew999/doors-try && cd doors-try
mise install
```

## Run a project

```sh
mise run dev doors-dev/doors-starter
```

This clones `github.com/doors-dev/doors-starter` to `<GOPATH>/src/github.com/doors-dev/doors-starter` if it isn't
there, generates its pages, and runs it. doors-starter listens on http://localhost:8080.

A project is `owner/repo`, then the app's folder when the app isn't at the repo's root:

```sh
mise run dev doors-dev/neui/examples/business-systems/backoffice   # http://localhost:8095
mise run dev sfzorin/morning30                                     # a real app, with its AI coach: http://localhost:8080
```

## Change it

Open the project's folder in your editor and save a `.gox`, `.go` or web file. The app is generated, built and
restarted, and a page you have open shows the change by itself, about 3 seconds later. A build that fails prints its
error; fix the file and save again.

For Claude Code, install doors-dev's [doors-skill](https://github.com/doors-dev/doors-skill) once and use `/doors`.

## Switch, list, remove

Stop `dev` with Ctrl-C and run it for another project. Two projects run side by side when they listen on different
ports (doors-starter always uses 8080).

```sh
mise run list                             # the Doors projects in your Go workspace
mise run unload doors-dev/doors-starter   # remove the clone, unless it has changes or commits not pushed
```
