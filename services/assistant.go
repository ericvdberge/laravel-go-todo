package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

// Tool is a function the assistant may call, with its parameters as a JSON
// Schema object.
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// ToolCall is the tool the assistant chose, with the arguments it filled in.
type ToolCall struct {
	Name      string
	Arguments json.RawMessage
}

// ToolCaller asks a language model which tool answers what someone said.
type ToolCaller interface {
	CallTool(ctx context.Context, instructions, input string, tools []Tool) (ToolCall, error)
}

// Assistant is a ToolCaller over any OpenAI-compatible chat completions API
// with tool calling: the `assistant` container of docker-compose.yml (a small
// model on llama.cpp), Ollama, or OpenAI itself.
type Assistant struct {
	Client openai.Client
	Model  string
}

// maxTokens is the most the model may write: a tool call with a 255-character
// title, the longest a todo can be, with room to spare.
const maxTokens = 150

func (a *Assistant) CallTool(ctx context.Context, instructions, input string, tools []Tool) (ToolCall, error) {
	params := openai.ChatCompletionNewParams{
		Model: a.Model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(instructions),
			openai.UserMessage(input),
		},
		// One tool call, always, and the same answer for the same sentence.
		ToolChoice:        openai.ChatCompletionToolChoiceOptionUnionParam{OfAuto: openai.String("required")},
		ParallelToolCalls: openai.Bool(false),
		Temperature:       openai.Float(0),
		// A tool call takes ~20 tokens. On a garbled transcript the model can
		// go on writing a title until the request times out (30 s).
		MaxTokens: openai.Int(maxTokens),
	}
	for _, t := range tools {
		params.Tools = append(params.Tools, openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  t.Parameters,
		}))
	}

	// Streamed, so that when ctx ends (a plan for words the visitor went on
	// from) the server stops at the next token instead of finishing the
	// answer, and so that the answer can be used the moment its arguments
	// are complete.
	stream := a.Client.Chat.Completions.NewStreaming(ctx, params)
	defer stream.Close()

	var acc openai.ChatCompletionAccumulator
	for stream.Next() {
		acc.AddChunk(stream.Current())
		if call, ok := complete(acc); ok {
			return call, nil
		}
	}
	if err := stream.Err(); err != nil {
		return ToolCall{}, err
	}
	if call, ok := complete(acc); ok {
		return call, nil
	}

	return ToolCall{}, errors.New("assistant: the model called no tool")
}

// complete returns the tool call in acc once its name and arguments are all
// there.
func complete(acc openai.ChatCompletionAccumulator) (ToolCall, bool) {
	if len(acc.Choices) == 0 || len(acc.Choices[0].Message.ToolCalls) == 0 {
		return ToolCall{}, false
	}
	call := acc.Choices[0].Message.ToolCalls[0].Function
	if call.Name == "" || !json.Valid([]byte(call.Arguments)) {
		return ToolCall{}, false
	}

	return ToolCall{Name: call.Name, Arguments: json.RawMessage(call.Arguments)}, true
}
