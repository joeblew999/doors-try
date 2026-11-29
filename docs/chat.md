# The chat

An app with an AI in it needs a model to talk to. Most talk to any server with OpenAI's chat API, and say where it is
in a setting. The workbench runs such a server that answers with Claude Code on your machine, and starts each app with
its setting pointing there: the AI runs on your Claude subscription, with no API key and no change to the app.

Two kinds of app have been run this way:

- **Neui apps**, such as Neui's back office demo. Neui puts an AI in a chat beside the pages, and it works the pages
  the developer marked for it. Its setting is `GENERIC_URL`.
- **Apps with an AI of their own**, such as [morning30](https://github.com/sfzorin/morning30), whose AI coach edits
  your workout program through a few tools. It is built directly on Doors, without Neui. Its setting is `AI_BASE_URL`.

## How

`mise run run` starts every app as `claudecode run -env ... -- go run .`. `claudecode` (`cmd/claudecode`):

1. starts a server on a free port on 127.0.0.1, with OpenAI's chat API;
2. runs the app with the settings in `projects/default.env` and `projects/<owner>/<repo>.env`, where `{chat}` is the
   server's address;
3. stops with the app.

## A project's settings

`projects/default.env` holds the settings every app is started with (Neui's). A project whose AI reads other settings
gets a file of its own, `projects/<owner>/<repo>.env`:

```sh
# projects/sfzorin/morning30.env
AI_BASE_URL={chat}
AI_API_KEY=local
AI_MODEL=claude-haiku-5-5
AI_FALLBACK=none
```

To add a project, read which settings its AI takes (its README), and write them in such a file. A setting you have
set yourself in your shell is left as it is. If you set a provider's key yourself (`ANTHROPIC_API_KEY`,
`OPENAI_API_KEY`, `GEMINI_API_KEY` or `DEEPSEEK_API_KEY`), nothing is served or set and the app uses yours.
`NEUI_CLAUDECODE_MODEL` picks the Claude model as `claude --model` takes it; the default is `haiku`.

## Inside the server

Each chat keeps one `claude -p` running between turns (`internal/claudecode`). The first turn sends the conversation;
each later turn sends only what is new, the results of the AI's tool calls and what you said. The answer comes back as
JSON checked against a schema: what to say, and which tools to call. Claude Code's own tools, MCP servers, skills and
your settings are all off.

## How fast

Measured on Neui's back office demo with Claude Haiku 5.5 (2026-11-29), from Send until the agent has finished.
morning30's coach, run by its own benchmark (`cmd/coachbench`), passed 8 of 8 program edits in 6 to 33 seconds each.
`claudecode` prints each turn's time.

- One turn takes 1 to 2.5 seconds, nearly all of it the model's own time; about 95% of a turn's input is cached.
- A plain reply is one turn: "Hello, what can you do here?" took 2.8 seconds.
- A question the AI has to work the pages for takes one turn per step. "How many orders are there in total?" took
  11.5 seconds, and "Which customer has spent the most?" 15.5 seconds: it read every page of the orders table. Its
  first line ("I'll open the customers list...") shows after the first turn. How many steps it takes is Neui's and
  the model's doing.

## For your own use only

Anthropic allows a Claude subscription for your own use of Claude Code. The server listens on this machine only. Don't
serve an app to other people this way: anything other people use needs an API key.
