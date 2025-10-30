package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	log.Error().
		Str("path", c.Path()).
		Str("method", c.Method()).
		Err(err).
		Msg("Request error")

	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
		"error": "server error",
	})
}
