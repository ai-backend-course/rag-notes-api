package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// GenerateEmbedding returns a vector for the given text.
// If USE_EMBEDDING_MOCK=1, it returns a fake vector for offline testing.
func GenerateEmbedding(text string) ([]float32, error) {
	if os.Getenv("USE_EMBEDDING_MOCK") == "1" {
		return mockEmbedding(text), nil
	}
	return openAIEmbedding(text)
}

// ToVectorString format []float32 as "[a, b, c]" for pgvector.
func ToVectorString(v []float32) string {
	s := strings.Trim(fmt.Sprint(v), "[]")
	s = strings.ReplaceAll(s, " ", ",")
	return "[" + s + "]"
}

type embReq struct {
	Input string `json:"input"`
	Model string `json:"model"`
}

type embResp struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func openAIEmbedding(text string) ([]float32, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("missing OPENAI_API_KEY")
	}

	model := os.Getenv("EMBEDDING_MODEL")
	if model == "" {
		model = "text-embedding-3-small"
	}

	body, _ := json.Marshal(embReq{Input: text, Model: model})
	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/embeddings", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding API returned %s", resp.Status)
	}

	var out embResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}
	return out.Data[0].Embedding, nil
}

// mockEmbedding makes repeatable fake 5-D vectors for offline runs.
func mockEmbedding(text string) []float32 {
	l := float32(len(text))
	return []float32{
		l / 10, (l / 100) + 0.01, float32(len(strings.Fields(text))) / 10,
		float32(len(text)%7) / 7, float32(len(text)%5) / 5,
	}
}
