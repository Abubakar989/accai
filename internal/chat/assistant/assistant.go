package assistant

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/acai-travel/tech-challenge/internal/chat/assistant/tools"
	"github.com/acai-travel/tech-challenge/internal/chat/model"
	"github.com/openai/openai-go/v2"
)

// Assistant manages conversation logic with OpenAI + tools
type Assistant struct {
	cli     openai.Client
	toolReg *tools.Registry
}

// New creates a new assistant instance
func New() *Assistant {
	reg := tools.NewRegistry()
	reg.Register(&tools.WeatherTool{}) // Register Weather tool
	reg.Register(&tools.HolidayTool{}) // Register Holiday tool (optional)
	reg.Register(&tools.DateTool{})
	reg.Register(&tools.JokeTool{}) // Register Date tool (optional)
	// Register Date tool (optional)

	return &Assistant{
		cli:     openai.NewClient(),
		toolReg: reg,
	}
}

// Title generates a conversation title based on the first user message
func (a *Assistant) Title(ctx context.Context, conv *model.Conversation) (string, error) {
	if len(conv.Messages) == 0 {
		return "Untitled conversation", nil
	}

	slog.InfoContext(ctx, "Generating title for conversation", "conversation_id", conv.ID)

	userMsg := conv.Messages[0].Content

	systemPrompt := `
You are a helpful assistant that generates short, descriptive titles for user messages.

Rules:
- Summarize the user's message into a concise topic title.
- Do NOT answer the question.
- Maximum 6 words.
- No punctuation at the end.
- Use sentence case.
Examples:
User: "What is the weather in Barcelona?"
→ "Weather in Barcelona"
User: "Explain quantum computing basics"
→ "Quantum computing basics"
User: "Who won the 2022 FIFA World Cup?"
→ "2022 FIFA World Cup winner"
`

	resp, err := a.cli.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModelO1,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(systemPrompt),
			openai.UserMessage(userMsg),
		},
	})
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 || strings.TrimSpace(resp.Choices[0].Message.Content) == "" {
		return "Untitled conversation", errors.New("empty response from OpenAI for title generation")
	}

	return sanitizeTitle(resp.Choices[0].Message.Content), nil
}

func sanitizeTitle(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"' .`)
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// Reply handles message + tool reasoning logic
func (a *Assistant) Reply(ctx context.Context, conv *model.Conversation) (string, error) {
	if len(conv.Messages) == 0 {
		return "", errors.New("conversation has no messages")
	}

	slog.InfoContext(ctx, "Generating reply for conversation", "conversation_id", conv.ID)

	msgs := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage(`You are a helpful, concise AI assistant.

You can use the following tools:
- 'get_weather': for any question about current or forecast weather.
- 'get_today_date': for date/time questions.
- 'get_holidays': for holiday questions.

Rules:
- If the user mentions "weather", "temperature", "forecast", "rain", or "sunny", 
  always call 'get_weather' instead of 'get_today_date'.
- Only use 'get_today_date' if the question is explicitly about time or date.
- Never guess weather data — always call a tool.`),
	}

	for _, m := range conv.Messages {
		switch m.Role {
		case model.RoleUser:
			msgs = append(msgs, openai.UserMessage(m.Content))
		case model.RoleAssistant:
			msgs = append(msgs, openai.AssistantMessage(m.Content))
		}
	}

	// Attach all registered tools
	toolsList := a.toolReg.ToolsToOpenAITools()

	for i := 0; i < 15; i++ {
		resp, err := a.cli.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    openai.ChatModelGPT4_1,
			Messages: msgs,
			Tools:    toolsList,
		})
		if err != nil {
			return "", err
		}

		if len(resp.Choices) == 0 {
			return "", errors.New("no choices returned by OpenAI")
		}

		message := resp.Choices[0].Message
		if len(message.ToolCalls) > 0 {
			msgs = append(msgs, message.ToParam())

			for _, call := range message.ToolCalls {
				slog.InfoContext(ctx, "Tool call received", "name", call.Function.Name, "args", call.Function.Arguments)
				fmt.Println("DEBUG TOOL CALL:", call.Function.Name, call.Function.Arguments)

				result, err := a.toolReg.Execute(ctx, call.Function.Name, call.Function.Arguments)
				if err != nil {
					msgs = append(msgs, openai.ToolMessage("tool error: "+err.Error(), call.ID))
					continue
				}
				msgs = append(msgs, openai.ToolMessage(result, call.ID))
			}
			continue
		}

		return message.Content, nil
	}

	return "", errors.New("too many tool calls, unable to generate reply")
}
