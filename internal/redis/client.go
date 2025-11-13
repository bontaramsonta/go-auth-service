package redis

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

var (
	Ctx    = context.Background()
	Client *redis.Client
)

// InitRedis initializes the Redis client connection
func InitRedis() {
	redisUrl := os.Getenv("REDIS_URL")
	opt, err := redis.ParseURL(redisUrl)
	opt.MaintNotificationsConfig = &maintnotifications.Config{
		Mode: maintnotifications.ModeDisabled,
	}
	if err != nil {
		log.Fatalf("Error parsing redis url from %s", redisUrl)
	}

	Client = redis.NewClient(opt)

	// Test the connection
	if err = Client.Ping(Ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	log.Println("Connected to Redis at", redisUrl)
}

// Set stores a key-value pair with optional expiration using Fiber context
func Set(c *fiber.Ctx, key string, value any, expiration time.Duration) error {
	return Client.Set(c.Context(), key, value, expiration).Err()
}

// Get retrieves a value by key using Fiber context
func Get(c *fiber.Ctx, key string) (string, error) {
	return Client.Get(c.Context(), key).Result()
}
