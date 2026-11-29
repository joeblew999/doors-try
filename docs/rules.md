# Rules

- **One repo.** The workbench and everything it needs are here. Don't split a part into its own repo.
- **mise runs everything.** Tools are pinned in `mise.toml`, tasks are in `mise.toml`, each one line, wired with
  `depends`. CI calls only `mise run` tasks. No other task runner, no service manager.
- **A project is someone's GitHub repo, run as it is.** The workbench never changes a project's code, and never
  copies a project into this repo. What a project can't do unchanged is a finding to write down, not a patch.
- **Projects live in the Go workspace**, `<GOPATH>/src/github.com/<owner>/<repo>`, next to every other repo.
- **Nothing here is a demo.** This repo holds the workbench only. Demos are projects, loaded from their own repos.
- **No stored secrets.** Cloudflare is reached with `cf` on this repo's own cf login, Fly with `fly`'s. No API
  token is made, and nothing goes in a keychain, a `.env` file or the repo.
- **Go code** goes in `cmd/<program>` and `internal/<package>`, and is tested: plain logic with ordinary tests, and
  anything that asks Claude Code with a test that is skipped in CI.
- **docs/ is the one place things are written.** `README.md`, `AGENTS.md` and `CLAUDE.md` only point here.
- **Prove it on a real project.** A change to the workbench is done when it has run on a doors-dev project: loaded,
  run, edited, and seen in a browser.
