package chat

import (
	"context"
	"testing"

	"github.com/acai-travel/tech-challenge/internal/chat/model"
	. "github.com/acai-travel/tech-challenge/internal/chat/testing"
	"github.com/acai-travel/tech-challenge/internal/pb"
	"github.com/google/go-cmp/cmp"
	"github.com/twitchtv/twirp"
	"google.golang.org/protobuf/testing/protocmp"
)

// mockAssistant is a lightweight stub for Assistant
type mockAssistant struct {
	title string
	reply string
}

func (m *mockAssistant) Title(ctx context.Context, conv *model.Conversation) (string, error) {
	return m.title, nil
}

func (m *mockAssistant) Reply(ctx context.Context, conv *model.Conversation) (string, error) {
	return m.reply, nil
}

func TestServer_DescribeConversation(t *testing.T) {
	ctx := context.Background()
	srv := NewServer(model.New(ConnectMongo()), nil)

	t.Run("describe existing conversation", WithFixture(func(t *testing.T, f *Fixture) {
		c := f.CreateConversation()

		out, err := srv.DescribeConversation(ctx, &pb.DescribeConversationRequest{ConversationId: c.ID.Hex()})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		got, want := out.GetConversation(), c.Proto()
		if !cmp.Equal(got, want, protocmp.Transform()) {
			t.Errorf("DescribeConversation() mismatch (-got +want):\n%s", cmp.Diff(got, want, protocmp.Transform()))
		}
	}))

	t.Run("describe non existing conversation should return 404", WithFixture(func(t *testing.T, f *Fixture) {
		_, err := srv.DescribeConversation(ctx, &pb.DescribeConversationRequest{ConversationId: "08a59244257c872c5943e2a2"})
		if err == nil {
			t.Fatal("expected error for non-existing conversation, got nil")
		}

		if te, ok := err.(twirp.Error); !ok || te.Code() != twirp.NotFound {
			t.Fatalf("expected twirp.NotFound error, got %v", err)
		}
	}))
}

func TestServer_StartConversation(t *testing.T) {
	ctx := context.Background()

	t.Run("start new conversation successfully", WithFixture(func(t *testing.T, f *Fixture) {
		// Mock Assistant for predictable output
		mockAssistant := &mockAssistant{
			title: "Mock Conversation Title",
			reply: "Hello! This is a mocked assistant reply.",
		}

		// Create test server with mock assistant
		srv := NewServer(model.New(ConnectMongo()), mockAssistant)

		// Create request
		req := &pb.StartConversationRequest{
			Message: "What is the weather in Barcelona?",
		}

		// Call the API
		resp, err := srv.StartConversation(ctx, req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// ✅ Validate API response
		if resp.GetConversationId() == "" {
			t.Error("expected non-empty conversation ID")
		}
		if resp.GetTitle() != "Mock Conversation Title" {
			t.Errorf("expected title %q, got %q", "Mock Conversation Title", resp.GetTitle())
		}
		if resp.GetReply() != "Hello! This is a mocked assistant reply." {
			t.Errorf("expected reply %q, got %q", "Hello! This is a mocked assistant reply.", resp.GetReply())
		}

		// ✅ Verify the conversation is stored in DB
		repo := model.New(ConnectMongo())
		conversation, err := repo.DescribeConversation(ctx, resp.GetConversationId())
		if err != nil {
			t.Fatalf("DescribeConversation failed: %v", err)
		}
		if conversation == nil {
			t.Fatal("expected conversation to be created, got nil")
		}
		if conversation.Title != "Mock Conversation Title" {
			t.Errorf("expected saved title %q, got %q", "Mock Conversation Title", conversation.Title)
		}
	}))
}
