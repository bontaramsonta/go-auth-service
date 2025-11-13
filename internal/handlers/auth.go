package handlers

import (
	"github.com/bontaramsonta/auth-service/internal/jwt"
	"github.com/bontaramsonta/auth-service/internal/models"

	"github.com/gofiber/fiber/v2"
)

func Signup(c *fiber.Ctx) error {
	var body models.User
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	// Hash password
	hashed, err := models.HashPassword(body.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to hash password"})
	}

	body.Password = hashed
	if err := body.Save(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to save user"})
	}

	return c.JSON(fiber.Map{"message": "signup successful"})
}

func Login(c *fiber.Ctx) error {
	var body models.User
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}

	user, err := models.GetUserByEmail(body.Email)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}

	if !models.CheckPassword(user.Password, body.Password) {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	token, err := jwt.GenerateToken(user.Email)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create token"})
	}

	return c.JSON(fiber.Map{"token": token})
}
