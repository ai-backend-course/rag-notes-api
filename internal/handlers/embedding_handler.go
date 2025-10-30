package handlers

import (
	"context"
	"fmt"
	"log"
	"notes-api-template/internal/database"
	"notes-api-template/internal/services"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmbeddingHandler struct {
	DB *pgxpool.Pool
}

type EmbeddingRequest struct {
	NoteID    int       `json:"note_id"`
	Embedding []float32 `json:"embedding"`
}

func (h *EmbeddingHandler) GetEmbeddingByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id parameter"})
	}

	row := h.DB.QueryRow(context.Background(),
		`SELECT note_id, embedding::text, created_at FROM embeddings WHERE id = $1`, id)

	var noteID int
	var embedding string
	var createdAt time.Time

	err = row.Scan(&noteID, &embedding, &createdAt)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"id":         id,
		"note_id":    noteID,
		"embedding":  embedding,
		"created_at": createdAt,
	})

}

// SearchEmbeddings finds the most semantically similar notes
func SearchEmbeddings(c *fiber.Ctx) error {
	db := database.Pool

	// Parse vector query param
	vectorStr := c.Query("vector", "")
	if vectorStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing 'vector' query parameter",
		})
	}

	// Clean and parse into []float32
	vectorStr = strings.Trim(vectorStr, "[]")
	parts := strings.Split(vectorStr, ",")
	vector := make([]float32, len(parts))
	for i, p := range parts {
		val, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("invalid vector value at index %d", i),
			})
		}
		vector[i] = float32(val)
	}

	// Parse limit param (default 5)
	limit, err := strconv.Atoi(c.Query("limit", "5"))
	if err != nil {
		limit = 5
	}

	// Convert Go slice -> pgvector string format
	vectorStr = fmt.Sprintf("[%s]", strings.Trim(strings.ReplaceAll(fmt.Sprint(vector), " ", ","), "[]"))

	// Build SQL query (cast to text for scan + vector for pgvector)
	query := `
		SELECT e.id, n.content, e.embedding::text, (1 - (e.embedding <=> $1::vector)) AS similarity
		FROM embeddings e
		JOIN notes n ON e.note_id = n.id
		ORDER BY e.embedding <=> $1::vector
		LIMIT $2;
	`

	// Execute query
	rows, err := db.Query(context.Background(), query, vectorStr, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "query failed: " + err.Error(),
		})
	}
	defer rows.Close()

	// Define result struct
	type Result struct {
		ID         int       `json:"id"`
		Content    string    `json:"content"`
		Embedding  []float32 `json:"embedding"`
		Similarity float64   `json:"score"`
	}

	results := []Result{}
	for rows.Next() {
		var (
			id           int
			content      string
			embeddingStr string
			similarity   float64
		)

		err := rows.Scan(&id, &content, &embeddingStr, &similarity)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "scan failed: " + err.Error(),
			})
		}

		// Parse "[0.12,0.23,0.45,0.67,0.89]" → []float32
		embeddingStr = strings.Trim(embeddingStr, "[]")
		parts := strings.Split(embeddingStr, ",")
		embedding := make([]float32, len(parts))
		for i, p := range parts {
			val, _ := strconv.ParseFloat(strings.TrimSpace(p), 32)
			embedding[i] = float32(val)
		}

		results = append(results, Result{
			ID:         id,
			Content:    content,
			Embedding:  embedding,
			Similarity: similarity,
		})
	}

	log.Printf("🧠 Total results appended: %d", len(results))
	return c.JSON(results)
}

// POST /embeddings : generate + insert new embedding
func CreateEmbedding(c *fiber.Ctx) error {
	db := database.Pool

	var body struct {
		NoteID  int    `json:"note_id"`
		Content string `json:"content"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON"})
	}
	if body.NoteID == 0 || strings.TrimSpace(body.Content) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "note_id and content are required"})
	}

	// generate embedding
	vec, err := services.GenerateEmbedding(body.Content)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "embedding generation failed: " + err.Error(),
		})
	}

	// convert + insert
	vecStr := services.ToVectorString(vec)
	const q = `INSERT INTO embeddings (note_id, embedding) VALUES ($1, $2::vector)`
	if _, err := db.Exec(context.Background(), q, body.NoteID, vecStr); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "database insert failed: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"message": "✅ embedding generated and saved",
		"note_id": body.NoteID,
	})
}

// AskQuestion performs semantic retrieval for a user query
func AskQuestion(c *fiber.Ctx) error {
	db := database.Pool

	// Parse query text
	queryText := c.Query("query", "")
	if queryText == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing ?query="})
	}

	// Generate an embedding for the question (mock or real)
	vec, err := services.GenerateEmbedding(queryText)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "embedding generation failed: " + err.Error(),
		})
	}

	vecStr := services.ToVectorString(vec)

	// Retrieve top 3 most similar notes
	sql := `
	SELECT n.id, n.content, (1 - (e.embedding <=> $1::vector)) AS similarity
	FROM embeddings e
	JOIN notes n ON e.note_id = n.id
	ORDER BY e.embedding <=> $1::vector
	LIMIT 3;
	`
	rows, err := db.Query(context.Background(), sql, vecStr)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	type Match struct {
		ID         int     `json:"id"`
		Content    string  `json:"content"`
		Similarity float64 `json:"score"`
	}

	matches := []Match{}
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.ID, &m.Content, &m.Similarity); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		matches = append(matches, m)
	}

	// Build a simple "context" string from top matches
	contextText := ""
	for i, m := range matches {
		contextText += fmt.Sprintf("(%d) %s \n", i+1, m.Content)
	}
	return c.JSON(fiber.Map{
		"query":   queryText,
		"context": contextText,
		"matches": matches,
	})
}

// POST /qa/anser ---- retrieves semantic context + generates an answer
func AnswerQuestion(c *fiber.Ctx) error {
	db := database.Pool

	var body struct {
		Query string `json:"query"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid JSON",
		})
	}
	if strings.TrimSpace(body.Query) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "query required",
		})
	}

	// Embed the query
	vec, err := services.GenerateEmbedding(body.Query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	vecStr := services.ToVectorString(vec)

	// Retrieve top-3 context chunks
	sql := `
	SELECT n.content
	FROM embeddings e
	JOIN notes n ON e.note_id = n.id 
	ORDER BY e.embedding <=> $1::vector
	LIMIT 3;
	`

	rows, err := db.Query(context.Background(), sql, vecStr)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var contextText string
	for rows.Next() {
		var content string
		if err := rows.Scan(&content); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		contextText += content + "\n"
	}

	// Generate answer
	answer, err := services.GenerateAnswer(contextText, body.Query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"query":   body.Query,
		"context": contextText,
		"answer":  answer,
	})
}
