package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/diogor/rest_api_base_go/internal/database"
	"github.com/diogor/rest_api_base_go/internal/handler"
	"github.com/diogor/rest_api_base_go/internal/middleware"
	"github.com/diogor/rest_api_base_go/internal/services"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	if err := database.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Disconnect()

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{
				"error": err.Error(),
			})
		},
	})

	app.Use(logger.New())
	app.Use(recover.New())

	authService := services.NewAuthService(database.Pool)
	authHandler := handler.NewAuthHandler(authService)
	jwtMiddleware := func(c *fiber.Ctx) error {
		return middleware.JWTAuth(authService)(c)
	}

	app.Get("/", jwtMiddleware, authHandler.Index)

	auth := app.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/token", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)

	log.Fatal(app.Listen(":3000"))
}
