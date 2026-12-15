package tests

import (
	"context"
	"encoding/json"
	"sync/atomic"

	"app/services"
)

// FakeAssistant answers every voice command with Call (or Err), and records
// what it was asked, in place of a language model.
type FakeAssistant struct {
	Call services.ToolCall
	Err  error

	Input string
	Tools []string
	// Asked counts the questions the assistant was asked.
	Asked atomic.Int32
}

// Calls returns a FakeAssistant that calls the named tool with args.
func Calls(name string, args map[string]any) *FakeAssistant {
	encoded, _ := json.Marshal(args)

	return &FakeAssistant{Call: services.ToolCall{Name: name, Arguments: encoded}}
}

func (f *FakeAssistant) CallTool(_ context.Context, _, input string, tools []services.Tool) (services.ToolCall, error) {
	f.Asked.Add(1)
	f.Input = input
	f.Tools = nil
	for _, t := range tools {
		f.Tools = append(f.Tools, t.Name)
	}

	return f.Call, f.Err
}
