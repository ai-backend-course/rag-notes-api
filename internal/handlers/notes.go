package handlers

import (
	"context"
	"net/http"
	"time"

	"notes-api-template/internal/database"

	"github.com/gofiber/fiber/v2"
)

type Note struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// GetNotes - returns all notes
func GetNotes(c *fiber.Ctx) error {
	rows, err := database.Pool.Query(context.Background(), "SELECT id, title, content, created_at FROM notes")
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		notes = append(notes, n)
	}

	return c.JSON(notes)
}

// CreateNote - inserts a new note
func CreateNote(c *fiber.Ctx) error {
	var n Note
	if err := c.BodyParser(&n); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	query := `INSERT INTO notes (title, content) VALUES ($1, $2) RETURNING id, created_at`
	err := database.Pool.QueryRow(context.Background(), query, n.Title, n.Content).Scan(&n.ID, &n.CreatedAt)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(n)
}
