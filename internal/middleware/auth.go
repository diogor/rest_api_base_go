package middleware

import (
	"strings"

	"github.com/diogor/rest_api_base_go/internal/exceptions"
	"github.com/diogor/rest_api_base_go/internal/services"
	"github.com/gofiber/fiber/v2"
)

func JWTAuth(authService *services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(exceptions.ErrorResponse{
				Error: "Authorization header missing",
				Code:  exceptions.InvalidCredentialsError,
			})
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(401).JSON(exceptions.ErrorResponse{
				Error: "Invalid authentication scheme",
				Code:  exceptions.InvalidCredentialsError,
			})
		}

		tokenString := parts[1]
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			return c.Status(401).JSON(exceptions.ErrorResponse{
				Error: "Invalid token",
				Code:  exceptions.InvalidTokenError,
			})
		}

		sub, ok := claims["sub"].(string)
		if !ok {
			return c.Status(401).JSON(exceptions.ErrorResponse{
				Error: "Could not validate credentials",
				Code:  exceptions.InvalidCredentialsError,
			})
		}

		c.Locals("user_id", sub)
		return c.Next()
	}
}
