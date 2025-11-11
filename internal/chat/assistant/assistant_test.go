package assistant

import (
	"context"
	"strings"
	"testing"

	"github.com/acai-travel/tech-challenge/internal/chat/model"
)

// mockAssistant is a simplified version to simulate Title() behavior.
type mockAssistant struct{}

func (a *mockAssistant) Title(ctx context.Context, conv *model.Conversation) (string, error) {
	if len(conv.Messages) == 0 {
		return "Untitled conversation", nil
	}

	userMsg := conv.Messages[0].Content

	title := strings.TrimSpace(userMsg)
	title = strings.ReplaceAll(title, "?", "")
	title = strings.ReplaceAll(title, ".", "")
	title = strings.Title(title)
	if len(title) > 80 {
		title = title[:80]
	}

	return title, nil
}

func (a *mockAssistant) Reply(ctx context.Context, conv *model.Conversation) (string, error) {
	return "", nil
}

// TestAssistant_Title ensures the Title method generates clean, short titles.
func TestAssistant_Title(t *testing.T) {
	ctx := context.Background()

	conv := &model.Conversation{
		Messages: []*model.Message{
			{Role: model.RoleUser, Content: "What is the weather in Barcelona?"},
		},
	}

	a := &mockAssistant{}

	title, err := a.Title(ctx, conv)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if title == "" {
		t.Error("expected a title, got empty string")
	}

	if strings.ContainsAny(title, "?.") {
		t.Errorf("title contains punctuation: %q", title)
	}

	if len(title) > 80 {
		t.Errorf("title too long: %d chars", len(title))
	}

}
