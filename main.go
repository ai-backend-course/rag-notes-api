package main

import (
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"notes-api-template/internal/database"
	"notes-api-template/internal/handlers"
	"notes-api-template/internal/middleware"
	"notes-api-template/internal/mocks"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	if err := godotenv.Load(); err != nil {
		log.Warn().Msg("No .env file found, using system environment variables")
	}

	database.Connect()

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
	})

	app.Use(middleware.RequestTimer())
	app.Use(middleware.Metrics())
	app.Use(middleware.Logger)

	app.Get("/health", handlers.HealthCheck)
	app.Get("/notes", handlers.GetNotes)
	app.Post("/notes", handlers.CreateNote)

	embeddingHandler := &handlers.EmbeddingHandler{DB: database.Pool}
	app.Post("/embeddings", handlers.CreateEmbedding)
	app.Get("/embeddings/search", handlers.SearchEmbeddings)
	app.Get("/embeddings/:id", embeddingHandler.GetEmbeddingByID)
	app.Get("/qa/ask", handlers.AskQuestion)
	app.Post("qa/answer", handlers.AnswerQuestion)
	embedder := &mocks.MockEmbedder{}
	generator := &mocks.MockGenerator{}

	queryHandler := &handlers.QueryHandler{
		DB:        database.Pool,
		Embedder:  embedder,
		Generator: generator,
	}

	app.Post("/query", queryHandler.HandleQuery)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Info().Str("port", port).Msg("🚀 Starting server")
	app.Listen(":" + port)
}
