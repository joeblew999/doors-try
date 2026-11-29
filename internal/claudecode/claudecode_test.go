package claudecode

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"neui.dev/api"
	"neui.dev/provider/claude"
)

var setCounter = api.Tool{
	Name:   "set_counter",
	Desc:   "Set the counter to a number",
	Schema: map[string]any{"type": "object", "properties": map[string]any{"count": map[string]any{"type": "integer"}}, "required": []string{"count"}},
}

// TestAnswerSchema checks the schema claude -p must answer with: one entry per tool, with that tool's own input schema,
// and no calls at all when there are no tools.
func TestAnswerSchema(t *testing.T) {
	var s struct {
		Properties struct {
			Calls struct {
				MaxItems *int `json:"maxItems"`
				Items    struct {
					AnyOf []struct {
						Properties struct {
							Tool  struct{ Const string } `json:"tool"`
							Input map[string]any         `json:"input"`
						} `json:"properties"`
					} `json:"anyOf"`
				} `json:"items"`
			} `json:"calls"`
		} `json:"properties"`
	}
	raw, err := answerSchema([]api.Tool{setCounter})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	calls := s.Properties.Calls.Items.AnyOf
	if len(calls) != 1 || calls[0].Properties.Tool.Const != "set_counter" || calls[0].Properties.Input["required"] == nil {
		t.Fatalf("one call to set_counter with its schema, got %s", raw)
	}

	raw, _ = answerSchema(nil)
	s.Properties.Calls.MaxItems = nil
	if err := json.Unmarshal(raw, &s); err != nil || s.Properties.Calls.MaxItems == nil || *s.Properties.Calls.MaxItems != 0 {
		t.Fatalf("no tools, no calls: got %s", raw)
	}
}

// TestTranscript checks that a tool call and its result reach the model as text it can read.
func TestTranscript(t *testing.T) {
	got := transcript([]api.Message{
		{Role: api.RoleUser, Content: api.Contents{api.ContentText{Text: "Set it to 7."}}},
		{Role: api.RoleAssistant, Content: api.Contents{api.ContentToolUse{ID: "c1", Name: "set_counter", Input: json.RawMessage(`{"count":7}`)}}},
		{Role: api.RoleUser, Content: api.Contents{api.ContentToolResult{ID: "c1", Content: api.UserContents{api.ContentText{Text: `{"count":7}`}}}}},
	})
	for _, want := range []string{"<user>\nSet it to 7.", `<call id="c1" tool="set_counter">{"count":7}</call>`, `<result id="c1">` + "\n" + `{"count":7}`} {
		if !strings.Contains(got, want) {
			t.Errorf("transcript has no %q:\n%s", want, got)
		}
	}
}

// TestClaude asks Claude Code, for real, to set a counter, and checks it calls the tool with 7. It runs where Claude
// Code is installed and signed in, and is skipped in CI.
func TestClaude(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("CI has no Claude Code")
	}
	p, err := New("haiku", claude.Haiku55)
	if err != nil {
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	req := api.Request{
		System:   "You run a page with a counter.",
		Tools:    []api.Tool{setCounter},
		Messages: []api.Message{{Role: api.RoleUser, Content: api.Contents{api.ContentText{Text: "Set the counter to 7."}}}},
	}
	var call api.EventTool
	var ended api.Event
	for e := range p.Stream(ctx, req) {
		switch e := e.(type) {
		case api.EventTool:
			call = e
		case api.EventOk, api.EventErr:
			ended = e
		}
	}
	if _, ok := ended.(api.EventOk); !ok {
		t.Fatalf("the turn ended with %#v", ended)
	}
	var in struct{ Count int }
	if call.Name != "set_counter" || json.Unmarshal([]byte(call.Args), &in) != nil || in.Count != 7 {
		t.Fatalf("want set_counter with count 7, got %q %s", call.Name, call.Args)
	}
}

// TestClaudeConversation runs two turns of one conversation, as Neui would send them, and checks the second reuses the
// first one's claude: one session, two turns, and the count asked for each time. Skipped in CI.
func TestClaudeConversation(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("CI has no Claude Code")
	}
	p, err := New("haiku", claude.Haiku55)
	if err != nil {
		t.Skip(err)
	}
	ask := func(msgs []api.Message) api.EventTool {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		var call api.EventTool
		for e := range p.Stream(ctx, api.Request{System: "You run a page with a counter.", Tools: []api.Tool{setCounter}, Messages: msgs}) {
			switch e := e.(type) {
			case api.EventTool:
				call = e
			case api.EventErr:
				t.Fatal(e.Err)
			}
		}
		return call
	}
	msgs := []api.Message{{Role: api.RoleUser, Content: api.Contents{api.ContentText{Text: "Set the counter to 7."}}}}
	first := ask(msgs)
	if first.Name != "set_counter" || !strings.Contains(first.Args, "7") {
		t.Fatalf("first turn: %+v", first)
	}
	msgs = append(msgs,
		api.Message{Role: api.RoleAssistant, Content: api.Contents{api.ContentToolUse{ID: first.ID, Name: first.Name, Input: json.RawMessage(first.Args)}}},
		api.Message{Role: api.RoleUser, Content: api.Contents{
			api.ContentToolResult{ID: first.ID, Content: api.UserContents{api.ContentText{Text: `{"count":7}`}}},
			api.ContentText{Text: "Now set it to 9."},
		}},
	)
	second := ask(msgs)
	if second.Name != "set_counter" || !strings.Contains(second.Args, "9") {
		t.Fatalf("second turn: %+v", second)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.sessions) != 1 || p.sessions[0].turns != 2 {
		t.Fatalf("want one session with two turns, got %d sessions", len(p.sessions))
	}
}
