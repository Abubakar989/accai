package tools

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v2"
)

// Tool interface – all tools must implement these methods
type Tool interface {
	Name() string
	Description() string
	Parameters() map[string]any
	Execute(ctx context.Context, args string) (string, error)
}

// Registry holds all registered tools
type Registry struct {
	tools map[string]Tool
}

// NewRegistry initializes a tool registry
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register adds a new tool to the registry
func (r *Registry) Register(t Tool) {
	r.tools[t.Name()] = t
}

// Execute runs a tool by name with given arguments
func (r *Registry) Execute(ctx context.Context, name, args string) (string, error) {
	if t, ok := r.tools[name]; ok {
		return t.Execute(ctx, args)
	}
	return "", fmt.Errorf("unknown tool: %s", name)
}

// ToolsToOpenAITools converts all tools to OpenAI tool definitions
func (r *Registry) ToolsToOpenAITools() []openai.ChatCompletionToolUnionParam {
	var out []openai.ChatCompletionToolUnionParam
	for _, t := range r.tools {
		out = append(out, openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
			Name:        t.Name(),
			Description: openai.String(t.Description()),
			Parameters:  t.Parameters(),
		}))
	}
	return out
}
