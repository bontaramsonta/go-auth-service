package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"github.com/bontaramsonta/auth-service/internal/handlers"
	"github.com/bontaramsonta/auth-service/internal/jwt"
	"github.com/bontaramsonta/auth-service/internal/middleware"
	"github.com/bontaramsonta/auth-service/internal/redis"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	redis.InitRedis()

	if err = jwt.LoadKeys("private.pem", "public.pem"); err != nil {
		log.Fatalf("Failed to load RSA keys: %v", err)
	}
	log.Println("RSA keys loaded successfully")

	app := fiber.New()

	// routes
	app.Post("/signup", handlers.Signup)
	app.Post("/login", handlers.Login)

	app.Get("/profile", middleware.RequireAuth, func(c *fiber.Ctx) error {
		email := c.Locals("userEmail").(string)
		return c.JSON(fiber.Map{"message": "welcome", "email": email})
	})

	log.Fatal(app.Listen(":8080"))
}
