package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
)

// DefaultRequestTimeout is the default timeout for API requests.
// This prevents indefinite blocking when WhatsApp servers are slow or unresponsive.
const DefaultRequestTimeout = 45 * time.Second

// SendRequestTimeout gives provider mutations enough time to upload media,
// consult the Signal identity store and wait for WhatsApp acknowledgement.
// The generic 45s deadline used to cancel these pre-dispatch phases under load.
const SendRequestTimeout = 120 * time.Second

func requestTimeout(c fiber.Ctx, fallback time.Duration) time.Duration {
	if c.Method() == fiber.MethodPost && strings.Contains(c.Path(), "/send/") {
		return SendRequestTimeout
	}
	return fallback
}

// RequestTimeout adds a deadline to all incoming HTTP requests.
// If the handler doesn't complete within the timeout, the context is cancelled
// and whatsmeow SDK calls will return context.DeadlineExceeded.
func RequestTimeout(timeout time.Duration) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), requestTimeout(c, timeout))
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	}
}
