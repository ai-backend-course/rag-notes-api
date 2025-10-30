package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

var (
	totalRequests int
	totalDuration time.Duration
)

func Metrics() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		totalRequests++
		totalDuration += duration

		log.Info().
			Int("total_requests", totalRequests).
			Float64("avg_duration", totalDuration.Seconds()/float64(totalRequests)).
			Msg("metrics update")

		return err
	}
}
