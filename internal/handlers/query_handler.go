package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Embedder interface {
	Embed(ctx context.Context, text string) (string, error)
}

type Generator interface {
	Generate(ctx context.Context, prompt string) (string, error)
}

// QueryHandler now uses real embedding + LLM services.
type QueryHandler struct {
	DB        *pgxpool.Pool
	Embedder  Embedder  // Interface for embeddings (mock or OpenAi)
	Generator Generator // Interface fo LLM answers
}

// HandleQuery receives a natural-language question,
// embeds it (mocked), retrieves similar notes, builds a prompt, and asks the LLM for an answer.
func (h *QueryHandler) HandleQuery(c *fiber.Ctx) error {
	// Parse input JSON
	var body struct {
		Query string `json:"query"`
		TopK  int    `json:"top_k"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}
	if body.Query == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "`query` is required"})
	}
	if body.TopK <= 0 || body.TopK > 10 {
		body.TopK = 3
	}

	// Derive a cancellable context (12 s timeout)
	ctx, cancel := context.WithTimeout(c.UserContext(), 12*time.Second)
	defer cancel()

	// Create embedding vector
	vector, err := h.Embedder.Embed(ctx, body.Query)
	if err != nil {
		fmt.Println("❌ embedding error:", err)
		return c.Status(500).JSON(fiber.Map{"error": "embedding failed"})
	}

	//  Retrieve top-3 similar notes using JOIN
	rows, err := h.DB.Query(ctx, `
        SELECT n.id, n.content, e.embedding <=> $1::vector AS distance
		FROM notes n
		JOIN embeddings e ON e.note_id = n.id
		ORDER BY distance
		LIMIT $2
    `, vector, body.TopK)
	if err != nil {
		fmt.Println("❌ vector search error:", err)
		return c.Status(500).JSON(fiber.Map{"error": "vector search failed"})
	}
	defer rows.Close()

	var contextText string
	for rows.Next() {
		var id int
		var content string
		var dist float64
		if err := rows.Scan(&id, &content, &dist); err != nil {
			continue
		}
		contextText += fmt.Sprintf("(%d | %.3f) %s\n", id, dist, content)
	}

	prompt := fmt.Sprintf("User question: %q\n\nContext: \n%s\n\nAnswer:", body.Query, contextText)
	answer, err := h.Generator.Generate(ctx, prompt)
	if err != nil {
		fmt.Println("❌ generation error:", err)
		return c.Status(500).JSON(fiber.Map{"error": "generation failed"})
	}

	fmt.Println("✅ generation OK")
	// 🧩 3️⃣ Respond with context + original query
	return c.JSON(fiber.Map{
		"query":   body.Query,
		"answer":  answer,
		"context": contextText,
	})
}
