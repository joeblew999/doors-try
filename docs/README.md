# doors-try

A workbench for developing any project built on [doors-dev](https://github.com/doors-dev)'s stack: Doors (web apps
in Go, with the page's state on the server), GoX (its page templates) and Neui (an AI in a chat that works the app's
pages). It exists to find out, on real projects, whether that stack is good for building web apps.

Each project is its own GitHub repo. The workbench clones it where all your repos live, runs it, runs it again each
time you save, and puts an app's AI on your Claude subscription. It never changes a project's code.

## Pages

- [Verdict](verdict.md): can this stack build everything a web app needs? What it covers, what it leaves to you, and what it can't do.
- [Getting started](getting-started.md): from nothing to a running project you are editing.
- [Tasks](tasks.md): every `mise run` task.
- [The chat](chat.md): how an app's AI runs on Claude Code, and how fast it is.
- [Deploying](deploy.md): one container on Fly behind Cloudflare, built and tried locally first; what is done and what is to do.
- [Rules](rules.md): the working rules for this repo.

## What is where

| Name | Where | What it is |
|---|---|---|
| The tasks | `mise.toml` | The whole workbench: `load`, `gen`, `build`, `run`, `dev`, `pack`, `up`, `down`, `infra:plan`, `infra:apply`, `tunnel`, `deploy`, `deploy:tunnel`, `deploy:check`, `list`, `unload` ([Tasks](tasks.md)) |
| The tools | `mise.toml`, `mise.lock` | Go, watchexec, flyctl, OpenTofu and fnox, pinned. A project's gox is the version its own `go.mod` requires |
| Fly's settings | `projects/fly.app.toml`, `projects/fly.tunnel.toml` | Every app's machine on Fly, and the tunnel connector's ([Deploying](deploy.md)) |
| The default image | `projects/Dockerfile` | How any Doors app becomes a container, for a project with no Dockerfile of its own ([Deploying](deploy.md)) |
| A project | `<GOPATH>/src/github.com/<owner>/<repo>` | A clone of its GitHub repo, next to all your other repos; not part of this repo |
| claudecode | `cmd/claudecode`, `internal/claudecode` | Serves Claude Code as an OpenAI-style server, so an app's AI needs no API key ([The chat](chat.md)) |
| A project's settings | `projects/default.env`, `projects/<owner>/<repo>.env` | Which of an app's settings get the chat server's address ([The chat](chat.md)) |
| Its build | `.bin/claudecode` | Built by the `claudecode` task when its source changes; not committed |
| Cloudflare, as code | `infra/` | The tunnel, each app's hostname and the rules, set up by OpenTofu ([Deploying](deploy.md)). `infra/apps.auto.tfvars` and the state file are yours and not committed |
| The deploy check | `cmd/deploycheck` | Proves from outside what Cloudflare caches and what it doesn't |
| The secrets | `fnox.toml` | Names of the keychain entries deploying needs; no values |
| CI | `.github/workflows/ci.yml` | Runs `mise run check`, then `mise run build doors-dev/doors-starter` |
