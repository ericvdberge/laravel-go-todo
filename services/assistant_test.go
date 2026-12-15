package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestTheAssistantAsksForOneToolCallAndReturnsIt(t *testing.T) {
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("the assistant posted to %s", r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&sent)
		// The arguments arrive in pieces, as a model writes them.
		stream(w,
			`{"index":0,"id":"c1","type":"function","function":{"name":"add_todo","arguments":""}}`,
			`{"index":0,"function":{"arguments":"{\"title\":"}}`,
			`{"index":0,"function":{"arguments":"\"Call mom\"}"}}`,
		)
	}))
	defer server.Close()

	assistant := &Assistant{
		Client: openai.NewClient(option.WithBaseURL(server.URL+"/v1"), option.WithAPIKey("x"), option.WithMaxRetries(0)),
		Model:  "m",
	}
	call, err := assistant.CallTool(t.Context(), "be helpful", "remind me to call mom", []Tool{
		{Name: "add_todo", Description: "Add a todo", Parameters: map[string]any{"type": "object"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if call.Name != "add_todo" || string(call.Arguments) != `{"title":"Call mom"}` {
		t.Errorf("got %s(%s)", call.Name, call.Arguments)
	}

	if sent["stream"] != true {
		t.Errorf("stream = %v, want true", sent["stream"])
	}
	if sent["tool_choice"] != "required" {
		t.Errorf("tool_choice = %v, want required", sent["tool_choice"])
	}
	if sent["max_tokens"] != float64(150) {
		t.Errorf("max_tokens = %v, want 150", sent["max_tokens"])
	}
	tools, _ := sent["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("sent tools %v", sent["tools"])
	}
	if name := tools[0].(map[string]any)["function"].(map[string]any)["name"]; name != "add_todo" {
		t.Errorf("sent the tool %v", name)
	}
}

func TestTheAssistantFailsWhenTheModelCallsNoTool(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"id":"1","object":"chat.completion.chunk","created":0,"model":"m","choices":[{"index":0,"delta":{"role":"assistant","content":"Sure!"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()

	assistant := &Assistant{Client: openai.NewClient(option.WithBaseURL(server.URL+"/v1"), option.WithAPIKey("x")), Model: "m"}
	if _, err := assistant.CallTool(t.Context(), "", "hi", nil); err == nil {
		t.Error("want an error when the model answers without a tool call")
	}
}

// stream answers like a chat completions server streaming tool call deltas.
func stream(w http.ResponseWriter, toolCalls ...string) {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, tc := range toolCalls {
		fmt.Fprintf(w, `data: {"id":"1","object":"chat.completion.chunk","created":0,"model":"m","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[%s]}}]}`+"\n\n", tc)
	}
	fmt.Fprint(w, `data: {"id":"1","object":"chat.completion.chunk","created":0,"model":"m","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n")
}
