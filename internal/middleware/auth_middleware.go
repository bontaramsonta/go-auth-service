package middleware

import (
	"strings"

	"github.com/bontaramsonta/auth-service/internal/jwt"
	"github.com/gofiber/fiber/v2"
)

// Protect routes that require authentication
func RequireAuth(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{"error": "missing Authorization header"})
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(401).JSON(fiber.Map{"error": "invalid Authorization format"})
	}

	claims, err := jwt.VerifyToken(parts[1])
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}

	// attach email to context for downstream handlers
	c.Locals("userEmail", claims.Email)

	return c.Next()
}
