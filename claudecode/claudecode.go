// Package claudecode is a Neui provider that answers with Claude Code on this machine (claude -p), so the chat runs on
// the Claude subscription Claude Code is signed in with, and needs no API key.
//
//	p, err := claudecode.New("haiku", claude.Haiku55)
//	app := doors.NewApp(page, neui.WithProvider(p))
//
// Each conversation keeps one claude -p running between turns: its first turn sends the conversation as text, and
// each turn after sends only what is new (the results of its calls, what the user said), so nothing starts again and
// the conversation stays cached. The answer comes back as JSON (Claude Code's --json-schema): what to say, and which
// of the page's tools to call with what input. Neui runs the calls and sends the results in the next turn, as with any
// provider. A claude for the next new conversation is started ahead and waits. Claude Code's own tools, MCP servers, skills and settings are
// all off, so it does nothing but answer.
//
// Anthropic allows a subscription for your own use of Claude Code: run this for yourself, on your own machine, and
// never as a server other people use. Anything else needs an API key (Neui's claude provider).
package claudecode

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"neui.dev/api"
)

// Provider is Claude Code as a Neui provider.
type Provider struct {
	bin   string    // the claude program
	alias string    // the model as claude --model takes it, such as "haiku"
	model api.Model // the model as Neui is told about it

	// Log, when set, gets one line per turn: how long it took, and how much of that was the model.
	Log func(format string, args ...any)

	mu       sync.Mutex
	warm     *claudeProc // started ahead for the next new conversation, waiting for its first turn
	sessions []*session  // conversations in progress, least recently used first
}

// maxSessions is how many conversations keep their claude running between turns.
const maxSessions = 3

// claudeProc is one claude -p that reads turns from stdin and writes a result line after each (stream-json).
type claudeProc struct {
	key     string // its arguments: a turn may use it only with the same ones
	cmd     *exec.Cmd
	dir     string
	stdin   io.WriteCloser
	stderr  bytes.Buffer
	results chan []byte   // each turn's result line, in order; closed when claude has exited
	done    chan struct{} // closed when claude has exited; then err is set
	err     error
}

// session is one conversation kept in one claude between turns, so each turn sends only what is new and the rest
// stays cached.
type session struct {
	proc  *claudeProc
	id    string // the prefix of the call ids it hands out
	seen  []byte // the request's messages through its last turn, as JSON
	n     int    // how many messages that was
	turns int
	apiMS int // claude reports the model's time added up over the session
	busy  bool
}

// start starts claude with args in an empty folder, so no project's files or CLAUDE.md are read.
func (p *Provider) start(args []string) (*claudeProc, error) {
	dir, err := os.MkdirTemp("", "claudecode-")
	if err != nil {
		return nil, err
	}
	c := &claudeProc{key: strings.Join(args, "\x00"), cmd: exec.Command(p.bin, args...), dir: dir,
		results: make(chan []byte, 4), done: make(chan struct{})}
	c.cmd.Dir = dir
	c.cmd.Stderr = &c.stderr
	stdout, err := c.cmd.StdoutPipe()
	if err == nil {
		c.stdin, err = c.cmd.StdinPipe()
	}
	if err == nil {
		err = c.cmd.Start()
	}
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	go func() {
		r := bufio.NewReader(stdout)
		for {
			line, err := r.ReadBytes('\n')
			var head struct{ Type string }
			if json.Unmarshal(line, &head) == nil && head.Type == "result" {
				c.results <- line
			}
			if err != nil {
				break
			}
		}
		c.err = c.cmd.Wait()
		close(c.results)
		close(c.done)
	}()
	return c, nil
}

// close ends c, if it is still running, and removes its folder.
func (c *claudeProc) close() {
	_ = c.stdin.Close()
	select {
	case <-c.done:
	case <-time.After(2 * time.Second):
		_ = c.cmd.Process.Kill()
		<-c.done
	}
	os.RemoveAll(c.dir)
}

func (c *claudeProc) alive() bool {
	select {
	case <-c.done:
		return false
	default:
		return true
	}
}

// fresh is a claude -p for a new conversation with these args: the one waiting, when it was started with the same
// args and is still waiting, else a new one. warm says which.
func (p *Provider) fresh(args []string) (c *claudeProc, warm bool, err error) {
	p.mu.Lock()
	w := p.warm
	p.warm = nil
	p.mu.Unlock()
	if w != nil {
		if w.alive() && w.key == strings.Join(args, "\x00") {
			return w, true, nil
		}
		w.close()
	}
	c, err = p.start(args)
	return c, false, err
}

// prewarm starts a claude -p with args and leaves it waiting for the next new conversation.
func (p *Provider) prewarm(args []string) {
	c, err := p.start(args)
	if err != nil {
		return
	}
	p.mu.Lock()
	old := p.warm
	p.warm = c
	p.mu.Unlock()
	if old != nil {
		old.close()
	}
}

// resume is the session this request continues: same arguments, the same messages up to its last turn, then that
// turn's answer with the call ids it handed out. Nil when there is none, such as a new conversation, or one Neui
// compacted.
func (p *Provider) resume(key string, msgs []api.Message) *session {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, s := range p.sessions {
		if s.busy || !s.proc.alive() || s.proc.key != key || len(msgs) <= s.n || msgs[s.n].Role != api.RoleAssistant {
			continue
		}
		ours := true
		for _, c := range msgs[s.n].Content {
			if use, ok := c.(api.ContentToolUse); ok && !strings.HasPrefix(use.ID, s.id+"_") {
				ours = false
			}
		}
		if seen, err := json.Marshal(msgs[:s.n]); !ours || err != nil || !bytes.Equal(seen, s.seen) {
			continue
		}
		s.busy = true
		p.sessions = append(append(p.sessions[:i:i], p.sessions[i+1:]...), s) // now the most recently used
		return s
	}
	return nil
}

// add keeps s, closing the least recently used session past maxSessions.
func (p *Provider) add(s *session) {
	p.mu.Lock()
	p.sessions = append(p.sessions, s)
	var old []*session
	for i := 0; len(p.sessions) > maxSessions && i < len(p.sessions); {
		if p.sessions[i].busy {
			i++
			continue
		}
		old = append(old, p.sessions[i])
		p.sessions = append(p.sessions[:i:i], p.sessions[i+1:]...)
	}
	p.mu.Unlock()
	for _, s := range old {
		s.proc.close()
	}
}

// drop forgets s and ends its claude.
func (p *Provider) drop(s *session) {
	p.mu.Lock()
	for i, t := range p.sessions {
		if t == s {
			p.sessions = append(p.sessions[:i:i], p.sessions[i+1:]...)
			break
		}
	}
	p.mu.Unlock()
	s.proc.close()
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
	args := []string{"-p",
		"--model", p.alias,
		"--effort", "low",
		"--tools", "", // none of Claude Code's own tools
		"--strict-mcp-config",      // no MCP servers
		"--disable-slash-commands", // no skills
		"--setting-sources", "",    // none of your settings, hooks, CLAUDE.md or memory
		"--no-session-persistence",
		"--input-format", "stream-json", // waits for the turn, so it can start before the turn comes
		"--output-format", "stream-json", "--verbose",
		"--json-schema", string(schema),
		"--system-prompt", systemPrompt(req),
	}
	key := strings.Join(args, "\x00")
	var prompt, how string
	s := p.resume(key, req.Messages)
	if s != nil {
		prompt = continuation(req.Messages[s.n+1:])
		how = fmt.Sprintf("same conversation, turn %d", s.turns+1)
	} else {
		c, warm, err := p.fresh(args)
		if err != nil {
			return fail(api.CodeUnknown, err)
		}
		id := make([]byte, 6)
		_, _ = rand.Read(id)
		s = &session{proc: c, id: "cc" + hex.EncodeToString(id), busy: true}
		p.add(s)
		go p.prewarm(args) // for the next new conversation
		prompt = transcript(req.Messages)
		how = "new conversation, claude started for it"
		if warm {
			how = "new conversation, claude already waiting"
		}
	}

	start := time.Now()
	msg, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": prompt}})
	if _, err := s.proc.stdin.Write(append(msg, '\n')); err != nil {
		p.drop(s)
		return fail(api.CodeUnknown, fmt.Errorf("claudecode: claude -p: %w: %s", err, s.proc.stderr.String()))
	}
	var line []byte
	var ok bool
	select {
	case line, ok = <-s.proc.results:
	case <-ctx.Done():
		p.drop(s)
		return nil, false
	}
	wall := time.Since(start)
	var res result
	if !ok || json.Unmarshal(line, &res) != nil {
		p.drop(s)
		return fail(api.CodeUnknown, fmt.Errorf("claudecode: claude -p stopped: %v: %s", s.proc.err, strings.TrimSpace(s.proc.stderr.String())))
	}
	if p.Log != nil {
		p.Log("claudecode: turn %s (%s): model %s; %d in, %d of them cached, %d out, %d thinking", wall.Round(10*time.Millisecond), how,
			(time.Duration(res.APIMS-s.apiMS) * time.Millisecond).Round(10*time.Millisecond),
			res.Usage.Input+res.Usage.CacheRead+res.Usage.CacheWrite, res.Usage.CacheRead, res.Usage.Output, res.Usage.Details.Thinking)
	}
	if res.IsError {
		p.drop(s)
		return fail(res.code(), fmt.Errorf("claudecode: claude -p (%s): %s", res.Subtype, res.Result))
	}
	if res.StopReason == "refusal" {
		p.drop(s)
		return fail(api.CodeRefused, fmt.Errorf("claudecode: refused: %s", res.Result))
	}
	seen, _ := json.Marshal(req.Messages)
	p.mu.Lock()
	s.seen, s.n, s.apiMS = seen, len(req.Messages), res.APIMS
	s.turns++
	turn := s.turns
	s.busy = false
	p.mu.Unlock()

	var a answer
	if len(res.Structured) == 0 || json.Unmarshal(res.Structured, &a) != nil {
		a = answer{Text: res.Result} // no JSON came back: take what it said as the text
	}
	events = append(events, api.EventStart{ID: fmt.Sprintf("%s_%d", s.id, turn), Model: p.model.Name})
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
		events = append(events, api.EventTool{Index: block, ID: fmt.Sprintf("%s_%d_%d", s.id, turn, i), Name: c.Tool, Args: input})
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

// transcript is the conversation as text, oldest first: the first turn of a session.
func transcript(msgs []api.Message) string {
	var b strings.Builder
	b.WriteString("The conversation so far, oldest first:\n\n")
	for _, m := range msgs {
		fmt.Fprintf(&b, "<%s>\n", m.Role)
		writeContents(&b, m.Content)
		fmt.Fprintf(&b, "</%s>\n\n", m.Role)
	}
	b.WriteString("Write the assistant's next turn.\n")
	return b.String()
}

// continuation is what came after the session's last answer: the results of its calls, and what the user said.
func continuation(msgs []api.Message) string {
	var b strings.Builder
	for _, m := range msgs {
		if m.Role != api.RoleUser {
			fmt.Fprintf(&b, "<%s>\n", m.Role)
			writeContents(&b, m.Content)
			fmt.Fprintf(&b, "</%s>\n", m.Role)
			continue
		}
		writeContents(&b, m.Content)
	}
	b.WriteString("\nWrite the assistant's next turn.\n")
	return b.String()
}

func writeContents(b *strings.Builder, contents api.Contents) {
	for _, c := range contents {
		switch c := c.(type) {
		case api.ContentText:
			b.WriteString(c.Text + "\n")
		case api.ContentToolUse:
			fmt.Fprintf(b, "<call id=%q tool=%q>%s</call>\n", c.ID, c.Name, c.Input)
		case api.ContentToolResult:
			if c.Error == api.ToolOk {
				fmt.Fprintf(b, "<result id=%q>\n", c.ID)
			} else {
				fmt.Fprintf(b, "<result id=%q error=%q>\n", c.ID, c.Error)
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
	Type       string          `json:"type"`
	IsError    bool            `json:"is_error"`
	Subtype    string          `json:"subtype"`
	Result     string          `json:"result"`
	SessionID  string          `json:"session_id"`
	StopReason string          `json:"stop_reason"`
	Status     *int            `json:"api_error_status"`
	Structured json.RawMessage `json:"structured_output"`
	APIMS      int             `json:"duration_api_ms"`
	TTFTMS     int             `json:"ttft_ms"`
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
