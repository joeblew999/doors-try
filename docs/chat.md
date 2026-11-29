# The chat

Neui puts an AI in a chat beside an app's pages. It needs a model. Neui's apps can talk to any server with OpenAI's
chat API (the `GENERIC_URL` setting), so the workbench gives them one that answers with Claude Code on your machine:
the chat runs on your Claude subscription, with no API key and no change to the app.

## How

`mise run run` starts every app as `claudecode run -- go run .`. `claudecode` (`cmd/claudecode`):

1. starts a server on a free port on 127.0.0.1, with OpenAI's chat API;
2. runs the app with `GENERIC_URL`, `GENERIC_MODEL`, `GENERIC_CONTEXT` and `SIMPLE_SCHEMAS` pointing at it;
3. stops with the app.

If you set a provider yourself (`GENERIC_URL`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY` or
`DEEPSEEK_API_KEY`), it sets nothing and the app uses yours. `NEUI_CLAUDECODE_MODEL` picks the Claude model as
`claude --model` takes it; the default is `haiku`.

Each chat keeps one `claude -p` running between turns (`internal/claudecode`). The first turn sends the conversation;
each later turn sends only what is new, the results of the AI's tool calls and what you said. The answer comes back as
JSON checked against a schema: what to say, and which of the page's tools to call. Claude Code's own tools, MCP
servers, skills and your settings are all off.

## How fast

Measured on Neui's back office demo with Claude Haiku 5.5 (2026-11-29), from Send until the agent has finished.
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
