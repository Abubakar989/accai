package tools

import (
	"context"
	"time"
)

type DateTool struct{}

func (t *DateTool) Name() string        { return "get_today_date" }
func (t *DateTool) Description() string { return "Get today's date and time in RFC3339 format." }

// ✅ FIXED: must include "properties" field even if empty
func (t *DateTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}

func (t *DateTool) Execute(ctx context.Context, args string) (string, error) {
	return time.Now().Format(time.RFC3339), nil
}
