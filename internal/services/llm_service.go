package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// GenerateAnswer builds a reply from context + query using OpenAI or mock mode.
func GenerateAnswer(context, query string) (string, error) {
	if os.Getenv("USE_LLM_MOCK") == "1" {
		return mockAnswer(context, query), nil
	}
	return openAIAnswer(context, query)
}

type chatReq struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResp struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func openAIAnswer(context, query string) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("missing OPENAI_API_KEY")
	}

	payload, _ := json.Marshal(chatReq{
		Model: "gpt-3.5-turbo",
		Messages: []chatMessage{
			{Role: "system", Content: "Answer clearly using the provided context."},
			{Role: "user", Content: fmt.Sprintf("Context:\n%s\n\nQuestion: %s", context, query)},
		},
	})

	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM request failed: %s", resp.Status)
	}

	var out chatResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}

	if len(out.Choices) == 0 {
		return "", fmt.Errorf("no answer returned")
	}
	return out.Choices[0].Message.Content, nil
}

// Mock Mode
func mockAnswer(context, query string) string {
	return fmt.Sprintf("[MOCK ANSWER]\nContext length: %d chars\nQ: %s\nA: This is a mock reply.",
		len(context), query)
}
