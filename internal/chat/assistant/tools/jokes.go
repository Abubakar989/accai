package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// JokeTool provides random programming jokes.
type JokeTool struct{}

// Name returns the tool's unique name.
func (t *JokeTool) Name() string { return "get_joke" }

// Description returns what this tool does.
func (t *JokeTool) Description() string {
	return "Tell a random programming joke fetched from an online API."
}

// Parameters defines any expected inputs (none in this case).
func (t *JokeTool) Parameters() map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": map[string]any{},
	}
}

// Execute fetches a random programming joke from an API.
func (t *JokeTool) Execute(ctx context.Context, args string) (string, error) {
	type JokeResponse struct {
		Setup     string `json:"setup"`
		Punchline string `json:"punchline"`
	}

	// Call the public joke API
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://official-joke-api.appspot.com/jokes/programming/random", nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Decode JSON response
	var jokes []JokeResponse
	if err := json.NewDecoder(resp.Body).Decode(&jokes); err != nil {
		return "", err
	}

	// Handle empty API response
	if len(jokes) == 0 {
		return "Couldn't find a joke right now — try again later!", nil
	}

	j := jokes[0]
	return fmt.Sprintf("Here's a joke for you:\n%s — %s", j.Setup, j.Punchline), nil
}
