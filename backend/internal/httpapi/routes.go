package httpapi

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New merakit app Fiber. pool boleh nil (mode tanpa DB).
func New(pool *pgxpool.Pool, allowOrigins []string) *fiber.App {
	app := fiber.New()
	app.Use(recover.New(), logger.New(), cors.New(cors.Config{AllowOrigins: allowOrigins}))

	api := app.Group("/api")
	api.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "db": dbStatus(pool)})
	})
	return app
}

func dbStatus(pool *pgxpool.Pool) string {
	if pool == nil {
		return "disabled"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return "error"
	}
	return "ok"
}
