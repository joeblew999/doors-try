package claudecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"neui.dev/api"
)

// OpenAI is p as a server with OpenAI's chat completions API (POST /v1/chat/completions, streaming or not), so an app
// that talks to any such server, such as Neui's generic provider through GENERIC_URL, gets Claude Code with no change
// to its code. Each request is one claude -p run; the model named in the request is ignored.
func (p *Provider) OpenAI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []any{map[string]any{"id": p.model.Name, "object": "model", "owned_by": "claude-code"}}})
	})
	mux.HandleFunc("POST /v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var in chatRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			oaiError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
			return
		}
		req, err := in.request()
		if err != nil {
			oaiError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
			return
		}
		var reply chatReply
		for e := range p.Stream(r.Context(), req) {
			reply.add(e)
		}
		if r.Context().Err() != nil {
			return
		}
		if reply.err != nil {
			status, kind := errStatus(reply.err.Code)
			oaiError(w, status, kind, reply.err.Err.Error())
			return
		}
		if in.Stream {
			reply.stream(w, p.model.Name, in.StreamOptions != nil && in.StreamOptions.IncludeUsage)
		} else {
			reply.whole(w, p.model.Name)
		}
	})
	return mux
}

// chatRequest is the part of a chat completions request this server reads.
type chatRequest struct {
	Messages []struct {
		Role       string          `json:"role"`
		Content    json.RawMessage `json:"content"`
		ToolCallID string          `json:"tool_call_id"`
		ToolCalls  []struct {
			ID       string `json:"id"`
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	} `json:"messages"`
	Tools []struct {
		Function struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			Parameters  json.RawMessage `json:"parameters"`
		} `json:"function"`
	} `json:"tools"`
	ToolChoice    json.RawMessage `json:"tool_choice"`
	Stream        bool            `json:"stream"`
	StreamOptions *struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
}

// request is in as Neui's Request: system messages become the system prompt, and the tool results that follow a turn
// go in one user message, as Neui keeps them.
func (in chatRequest) request() (api.Request, error) {
	var req api.Request
	var system []string
	for _, m := range in.Messages {
		text, err := contentText(m.Content)
		if err != nil {
			return req, fmt.Errorf("a %s message: %w", m.Role, err)
		}
		switch m.Role {
		case "system", "developer":
			system = append(system, text)
		case "user":
			req.Messages = append(req.Messages, api.Message{Role: api.RoleUser, Content: api.Contents{api.ContentText{Text: text}}})
		case "assistant":
			var c api.Contents
			if text != "" {
				c = append(c, api.ContentText{Text: text})
			}
			for _, t := range m.ToolCalls {
				c = append(c, api.ContentToolUse{ID: t.ID, Name: t.Function.Name, Input: json.RawMessage(t.Function.Arguments)})
			}
			req.Messages = append(req.Messages, api.Message{Role: api.RoleAssistant, Content: c})
		case "tool":
			result := api.ContentToolResult{ID: m.ToolCallID, Content: api.UserContents{api.ContentText{Text: text}}}
			if n := len(req.Messages); n > 0 && req.Messages[n-1].Role == api.RoleUser && isResults(req.Messages[n-1].Content) {
				req.Messages[n-1].Content = append(req.Messages[n-1].Content, result)
			} else {
				req.Messages = append(req.Messages, api.Message{Role: api.RoleUser, Content: api.Contents{result}})
			}
		default:
			return req, fmt.Errorf("unknown role %q", m.Role)
		}
	}
	req.System = strings.Join(system, "\n\n")
	for _, t := range in.Tools {
		var schema any
		if len(t.Function.Parameters) > 0 && string(t.Function.Parameters) != "null" {
			schema = t.Function.Parameters
		}
		req.Tools = append(req.Tools, api.Tool{Name: t.Function.Name, Desc: t.Function.Description, Schema: schema})
	}
	var choice any
	_ = json.Unmarshal(in.ToolChoice, &choice)
	switch c := choice.(type) {
	case string:
		switch c {
		case "none":
			req.ToolChoice = api.ToolChoiceNone
		case "required":
			req.ToolChoice = api.ToolChoiceAny
		}
	case map[string]any:
		if f, ok := c["function"].(map[string]any); ok {
			if name, ok := f["name"].(string); ok {
				req.ToolChoice = api.ToolChoice(name)
			}
		}
	}
	return req, nil
}

func isResults(c api.Contents) bool {
	for _, b := range c {
		if _, ok := b.(api.ContentToolResult); !ok {
			return false
		}
	}
	return len(c) > 0
}

// contentText is a message's content as text: a string, or the text of its parts. This model reads text only, so an
// image becomes a note.
func contentText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s, nil
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", errors.New("content is neither text nor a list of parts")
	}
	var b strings.Builder
	for _, p := range parts {
		if p.Type == "text" {
			b.WriteString(p.Text)
		} else {
			fmt.Fprintf(&b, "[%s, not shown: this model reads text only]", p.Type)
		}
	}
	return b.String(), nil
}

// chatReply collects one turn's events.
type chatReply struct {
	id    string
	text  strings.Builder
	calls []api.EventTool
	usage api.EventUsage
	err   *api.EventErr
}

func (r *chatReply) add(e api.Event) {
	switch e := e.(type) {
	case api.EventStart:
		r.id = e.ID
	case api.EventText:
		r.text.WriteString(e.Text)
	case api.EventTool:
		r.calls = append(r.calls, e)
	case api.EventUsage:
		r.usage = e
	case api.EventErr:
		r.err = &e
	}
}

func (r *chatReply) finish() string {
	if len(r.calls) > 0 {
		return "tool_calls"
	}
	return "stop"
}

func (r *chatReply) toolCalls() []map[string]any {
	calls := make([]map[string]any, len(r.calls))
	for i, c := range r.calls {
		calls[i] = map[string]any{"index": i, "id": c.ID, "type": "function", "function": map[string]any{"name": c.Name, "arguments": c.Args}}
	}
	return calls
}

func (r *chatReply) usageJSON() map[string]any {
	u := r.usage
	return map[string]any{
		"prompt_tokens":             u.Input + u.CacheRead + u.CacheWrite,
		"completion_tokens":         u.Output + u.Reasoning,
		"total_tokens":              u.Input + u.CacheRead + u.CacheWrite + u.Output + u.Reasoning,
		"prompt_tokens_details":     map[string]any{"cached_tokens": u.CacheRead, "cache_write_tokens": u.CacheWrite},
		"completion_tokens_details": map[string]any{"reasoning_tokens": u.Reasoning},
	}
}

// stream writes the reply as server-sent chunks: the text, the tool calls, the finish reason, the usage, [DONE].
func (r *chatReply) stream(w http.ResponseWriter, model string, usage bool) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	created := time.Now().Unix()
	send := func(choices []any, extra map[string]any) {
		chunk := map[string]any{"id": r.id, "object": "chat.completion.chunk", "created": created, "model": model, "choices": choices}
		for k, v := range extra {
			chunk[k] = v
		}
		raw, _ := json.Marshal(chunk)
		fmt.Fprintf(w, "data: %s\n\n", raw)
	}
	delta := map[string]any{"role": "assistant"}
	if r.text.Len() > 0 {
		delta["content"] = r.text.String()
	}
	if len(r.calls) > 0 {
		delta["tool_calls"] = r.toolCalls()
	}
	send([]any{map[string]any{"index": 0, "delta": delta, "finish_reason": nil}}, nil)
	send([]any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": r.finish()}}, nil)
	if usage {
		send([]any{}, map[string]any{"usage": r.usageJSON()})
	}
	fmt.Fprint(w, "data: [DONE]\n\n")
}

// whole writes the reply as one chat completion.
func (r *chatReply) whole(w http.ResponseWriter, model string) {
	msg := map[string]any{"role": "assistant", "content": r.text.String()}
	if len(r.calls) > 0 {
		msg["tool_calls"] = r.toolCalls()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": r.id, "object": "chat.completion", "created": time.Now().Unix(), "model": model,
		"choices": []any{map[string]any{"index": 0, "message": msg, "finish_reason": r.finish()}},
		"usage":   r.usageJSON(),
	})
}

func errStatus(code api.ErrCode) (int, string) {
	switch code {
	case api.CodeBusy:
		return http.StatusTooManyRequests, "rate_limit_error"
	case api.CodeAccess:
		return http.StatusUnauthorized, "authentication_error"
	case api.CodeTooLarge:
		return http.StatusRequestEntityTooLarge, "invalid_request_error"
	case api.CodeContextLength:
		return http.StatusBadRequest, "context_length_exceeded"
	case api.CodeInvalid, api.CodeRefused:
		return http.StatusBadRequest, "invalid_request_error"
	}
	return http.StatusInternalServerError, "server_error"
}

func oaiError(w http.ResponseWriter, status int, kind, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": msg, "type": kind, "code": kind}})
}
