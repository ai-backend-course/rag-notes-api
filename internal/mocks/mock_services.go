package mocks

import "context"

type MockEmbedder struct{}

func (m *MockEmbedder) Embed(ctx context.Context, text string) (string, error) {
	return "[0.1, 0.2, 0.3]", nil
}

type MockGenerator struct{}

func (m *MockGenerator) Generate(ctx context.Context, prompt string) (string, error) {
	return "mock answer generated successfully", nil
}
