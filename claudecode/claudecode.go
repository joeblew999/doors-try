// Package claudecode is a Neui provider that answers with Claude Code on this machine (claude -p), so the chat runs on
// the Claude subscription Claude Code is signed in with, and needs no API key.
//
//	p, err := claudecode.New("haiku", claude.Haiku55)
//	app := doors.NewApp(page, neui.WithProvider(p))
//
// Each turn runs claude -p once. The conversation goes in as text, and the answer comes back as JSON (Claude Code's
// --json-schema): what to say, and which of the page's tools to call with what input. Neui runs the calls and sends
// the results in the next turn, as with any provider. Claude Code's own tools, MCP servers, skills and settings are
// all off, so it does nothing but answer.
//
// Anthropic allows a subscription for your own use of Claude Code: run this for yourself, on your own machine, and
// never as a server other people use. Anything else needs an API key (Neui's claude provider).
package claudecode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"neui.dev/api"
)

// Provider is Claude Code as a Neui provider.
type Provider struct {
	bin   string    // the claude program
	alias string    // the model as claude --model takes it, such as "haiku"
	model api.Model // the model as Neui is told about it
}

// New finds Claude Code (see Find). alias is the model as claude --model takes it ("haiku", "sonnet", "opus"), and
// model is what Neui is told about it, such as claude.Haiku55.
func New(alias string, model api.Model) (*Provider, error) {
	bin, err := Find()
	if err != nil {
		return nil, err
	}
	model.Inputs = nil         // text only: the conversation goes to claude -p as text
	model.SimpleSchemas = true // each tool's schema goes inside the answer's schema, so no references
	return &Provider{bin: bin, alias: alias, model: model}, nil
}

// Find is the claude program: CLAUDE_BIN when set, else claude on PATH, else where Claude Code installs itself. A
// service manager such as pitchfork or launchd runs programs with a short PATH that has none of these, hence the
// list.
func Find() (string, error) {
	if bin := os.Getenv("CLAUDE_BIN"); bin != "" {
		return bin, nil
	}
	if bin, err := exec.LookPath("claude"); err == nil {
		return bin, nil
	}
	home, _ := os.UserHomeDir()
	for _, bin := range []string{
		filepath.Join(home, ".local", "bin", "claude"),    // the native installer
		filepath.Join(home, ".claude", "local", "claude"), // the older local install
		"/opt/homebrew/bin/claude",                        // Homebrew on Apple silicon
		"/usr/local/bin/claude",                           // Homebrew on Intel, npm -g
	} {
		if info, err := os.Stat(bin); err == nil && !info.IsDir() {
			return bin, nil
		}
	}
	return "", errors.New("claudecode: Claude Code (claude) not found: install it, or set CLAUDE_BIN")
}

// Model is the model New was given.
func (p *Provider) Model() api.Model { return p.model }

// Stream runs one turn of claude -p and delivers its answer. A cancelled ctx stops claude and closes the channel
// with no ending.
func (p *Provider) Stream(ctx context.Context, req api.Request) <-chan api.Event {
	out := make(chan api.Event, 8)
	go func() {
		defer close(out)
		events, done := p.turn(ctx, req)
		if !done {
			return
		}
		for _, e := range events {
			select {
			case out <- e:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// turn runs claude -p for req. done is false when ctx was cancelled, and then there are no events.
func (p *Provider) turn(ctx context.Context, req api.Request) (events []api.Event, done bool) {
	fail := func(code api.ErrCode, err error) ([]api.Event, bool) {
		return []api.Event{api.EventErr{Code: code, Err: err}}, true
	}
	schema, err := answerSchema(req.Tools)
	if err != nil {
		return fail(api.CodeInvalid, fmt.Errorf("claudecode: a tool's schema: %w", err))
	}
	// An empty folder to run in, so no project's files or CLAUDE.md are read.
	dir, err := os.MkdirTemp("", "claudecode-")
	if err != nil {
		return fail(api.CodeUnknown, err)
	}
	defer os.RemoveAll(dir)

	cmd := exec.CommandContext(ctx, p.bin, "-p",
		"--model", p.alias,
		"--effort", "low",
		"--tools", "", // none of Claude Code's own tools
		"--strict-mcp-config",      // no MCP servers
		"--disable-slash-commands", // no skills
		"--setting-sources", "",    // none of your settings, hooks, CLAUDE.md or memory
		"--no-session-persistence",
		"--output-format", "json",
		"--json-schema", string(schema),
		"--system-prompt", systemPrompt(req),
	)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(transcript(req.Messages))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()
	if ctx.Err() != nil {
		return nil, false
	}

	var res result
	if err := json.Unmarshal(stdout.Bytes(), &res); err != nil {
		said := strings.TrimSpace(stderr.String() + "\n" + stdout.String())
		return fail(api.CodeUnknown, fmt.Errorf("claudecode: claude -p: %v: %s", runErr, said))
	}
	if res.IsError || runErr != nil {
		return fail(res.code(), fmt.Errorf("claudecode: claude -p (%s): %s", res.Subtype, res.Result))
	}
	if res.StopReason == "refusal" {
		return fail(api.CodeRefused, fmt.Errorf("claudecode: refused: %s", res.Result))
	}

	var a answer
	if len(res.Structured) == 0 || json.Unmarshal(res.Structured, &a) != nil {
		a = answer{Text: res.Result} // no JSON came back: take what it said as the text
	}
	events = append(events, api.EventStart{ID: res.SessionID, Model: p.model.Name})
	block := 0
	if a.Text != "" {
		events = append(events, api.EventText{Index: block, Text: a.Text})
		block++
	}
	for i, c := range a.Calls {
		input := string(c.Input)
		if input == "" || input == "null" {
			input = "{}"
		}
		events = append(events, api.EventTool{Index: block, ID: fmt.Sprintf("%s_%d", res.SessionID, i), Name: c.Tool, Args: input})
		block++
	}
	u := res.Usage
	thinking := min(max(u.Details.Thinking, 0), u.Output)
	events = append(events,
		api.EventUsage{Input: u.Input, Output: u.Output - thinking, Reasoning: thinking, CacheRead: u.CacheRead, CacheWrite: u.CacheWrite},
		api.EventOk{Code: api.CodeTurn},
	)
	return events, true
}

// answer is what the model gives back each turn, as answerSchema describes it.
type answer struct {
	Text  string `json:"text"`
	Calls []struct {
		Tool  string          `json:"tool"`
		Input json.RawMessage `json:"input"`
	} `json:"calls"`
}

// answerSchema is the JSON Schema the answer must meet: text, and calls to the page's tools, each with the input that
// tool's own schema asks for.
func answerSchema(tools []api.Tool) ([]byte, error) {
	calls := []any{}
	for _, t := range tools {
		input := t.Schema
		if input == nil {
			input = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		calls = append(calls, map[string]any{
			"type":       "object",
			"properties": map[string]any{"tool": map[string]any{"const": t.Name}, "input": input},
			"required":   []string{"tool", "input"},
		})
	}
	list := map[string]any{
		"type":        "array",
		"description": "the page's tools to call now, in order; the app runs them and sends their results in the next message",
	}
	if len(calls) == 0 {
		list["maxItems"] = 0
	} else {
		list["items"] = map[string]any{"anyOf": calls}
	}
	return json.Marshal(map[string]any{
		"type": "object",
		"properties": map[string]any{
			"text":  map[string]any{"type": "string", "description": "what to say to the user now; empty when only calling tools"},
			"calls": list,
		},
		"required": []string{"text", "calls"},
	})
}

// systemPrompt is Neui's system prompt, with how to answer and call tools here, and the page's tools.
func systemPrompt(req api.Request) string {
	var b strings.Builder
	b.WriteString(req.System)
	b.WriteString(`

# How to answer here

You give each answer through the StructuredOutput tool: "text" is what you say to the user, and "calls" lists the
page's tools to call now, each with its input. The page's tools are listed below. They are not tools you can call
yourself: name them in "calls", and the app runs them and sends you their results in the next message. When you call
tools, keep "text" short or empty and wait for the results before saying what happened.
`)
	switch c := req.ToolChoice; c {
	case api.ToolChoiceNone:
		b.WriteString("\nCall no tools this turn: leave \"calls\" empty.\n")
	case api.ToolChoiceAny:
		b.WriteString("\nCall at least one tool this turn.\n")
	default:
		if name, ok := c.Tool(); ok {
			fmt.Fprintf(&b, "\nCall the tool %q this turn.\n", name)
		}
	}
	if len(req.Tools) > 0 {
		b.WriteString("\n# The page's tools\n\n")
		for _, t := range req.Tools {
			fmt.Fprintf(&b, "- %s: %s\n", t.Name, t.Desc)
		}
	}
	return b.String()
}

// transcript is the conversation as text, oldest first, for claude -p to read on stdin.
func transcript(msgs []api.Message) string {
	var b strings.Builder
	b.WriteString("The conversation so far, oldest first:\n\n")
	for _, m := range msgs {
		fmt.Fprintf(&b, "<%s>\n", m.Role)
		for _, c := range m.Content {
			switch c := c.(type) {
			case api.ContentText:
				b.WriteString(c.Text + "\n")
			case api.ContentToolUse:
				fmt.Fprintf(&b, "<call id=%q tool=%q>%s</call>\n", c.ID, c.Name, c.Input)
			case api.ContentToolResult:
				if c.Error == api.ToolOk {
					fmt.Fprintf(&b, "<result id=%q>\n", c.ID)
				} else {
					fmt.Fprintf(&b, "<result id=%q error=%q>\n", c.ID, c.Error)
				}
				for _, r := range c.Content {
					b.WriteString(note(r) + "\n")
				}
				b.WriteString("</result>\n")
			case api.ContentReasoning, api.ContentOpaque:
				// another model's own data: nothing to read
			default:
				b.WriteString(note(c) + "\n")
			}
		}
		fmt.Fprintf(&b, "</%s>\n\n", m.Role)
	}
	b.WriteString("Write the assistant's next turn.\n")
	return b.String()
}

// note is a block as text: its text, or a line saying what it was.
func note(c api.Content) string {
	switch c := c.(type) {
	case api.ContentText:
		return c.Text
	case api.ContentImage:
		return "[an image, not shown: this model reads text only]"
	case api.ContentDocument:
		return fmt.Sprintf("[a document %q, not shown]", c.Name)
	}
	raw, _ := json.Marshal(c)
	return string(raw)
}

// result is what claude -p --output-format json prints.
type result struct {
	IsError    bool            `json:"is_error"`
	Subtype    string          `json:"subtype"`
	Result     string          `json:"result"`
	SessionID  string          `json:"session_id"`
	StopReason string          `json:"stop_reason"`
	Status     *int            `json:"api_error_status"`
	Structured json.RawMessage `json:"structured_output"`
	Usage      struct {
		Input      int `json:"input_tokens"`
		Output     int `json:"output_tokens"`
		CacheRead  int `json:"cache_read_input_tokens"`
		CacheWrite int `json:"cache_creation_input_tokens"`
		Details    struct {
			Thinking int `json:"thinking_tokens"`
		} `json:"output_tokens_details"`
	} `json:"usage"`
}

// code is what Neui should do about a failed run.
func (r result) code() api.ErrCode {
	if r.Status != nil {
		switch s := *r.Status; {
		case s == 429 || s == 529:
			return api.CodeBusy
		case s == 401 || s == 403:
			return api.CodeAccess
		case s == 413:
			return api.CodeTooLarge
		case s == 400:
			if strings.Contains(r.Result, "too long") {
				return api.CodeContextLength
			}
			return api.CodeInvalid
		case s >= 500:
			return api.CodeBusy
		}
	}
	if strings.Contains(strings.ToLower(r.Result), "log in") || strings.Contains(strings.ToLower(r.Result), "login") {
		return api.CodeAccess
	}
	return api.CodeUnknown
}
