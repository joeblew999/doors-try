package claudecode

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"neui.dev/api"
	"neui.dev/provider/claude"
	"neui.dev/provider/generic"
)

// TestOpenAIRequest checks a chat completions request becomes the Request Neui would have made: the system prompt,
// the call, both results in one user message, the tool and the tool choice.
func TestOpenAIRequest(t *testing.T) {
	var in chatRequest
	err := json.Unmarshal([]byte(`{
		"messages": [
			{"role": "system", "content": "You run a page."},
			{"role": "user", "content": [{"type": "text", "text": "Set both."}]},
			{"role": "assistant", "content": null, "tool_calls": [
				{"id": "a", "type": "function", "function": {"name": "set_counter", "arguments": "{\"count\":1}"}},
				{"id": "b", "type": "function", "function": {"name": "set_counter", "arguments": "{\"count\":2}"}}]},
			{"role": "tool", "tool_call_id": "a", "content": "ok"},
			{"role": "tool", "tool_call_id": "b", "content": "ok"}],
		"tools": [{"type": "function", "function": {"name": "set_counter", "description": "Set it", "parameters": {"type": "object"}}}],
		"tool_choice": "required"}`), &in)
	if err != nil {
		t.Fatal(err)
	}
	req, err := in.request()
	if err != nil {
		t.Fatal(err)
	}
	if req.System != "You run a page." || len(req.Messages) != 3 || len(req.Messages[2].Content) != 2 || req.ToolChoice != api.ToolChoiceAny || len(req.Tools) != 1 {
		t.Fatalf("got %+v", req)
	}
	if use, ok := req.Messages[1].Content[1].(api.ContentToolUse); !ok || use.ID != "b" || string(use.Input) != `{"count":2}` {
		t.Fatalf("second call: %#v", req.Messages[1].Content)
	}
}

// TestOpenAIWithNeui runs Neui's own generic provider, the one GENERIC_URL sets, against this server, which asks
// Claude Code for real. It checks the turn ends well with a call to set_counter with 7. Skipped in CI.
func TestOpenAIWithNeui(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("CI has no Claude Code")
	}
	cc, err := New("haiku", claude.Haiku55)
	if err != nil {
		t.Skip(err)
	}
	srv := httptest.NewServer(cc.OpenAI())
	defer srv.Close()
	neuiSide, err := generic.New(generic.Conf{Model: api.Model{Name: "claude-haiku-5-5", SimpleSchemas: true}, BaseURL: srv.URL + "/v1"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var call api.EventTool
	var ended api.Event
	for e := range neuiSide.Stream(ctx, api.Request{
		System:   "You run a page with a counter.",
		Tools:    []api.Tool{setCounter},
		Messages: []api.Message{{Role: api.RoleUser, Content: api.Contents{api.ContentText{Text: "Set the counter to 7."}}}},
	}) {
		switch e := e.(type) {
		case api.EventTool:
			if e.Name != "" {
				call.Name = e.Name
			}
			call.Args += e.Args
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
