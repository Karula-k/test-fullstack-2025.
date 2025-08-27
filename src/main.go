package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"os"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

type User struct {
	RealName string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var ctx = context.Background()

func main() {

	// Load .env 
	_ = godotenv.Load()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := 0
	if os.Getenv("REDIS_DB") != "" {
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	app := fiber.New()

	app.Post("/login", func(c *fiber.Ctx) error {
		type LoginRequest struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		var req LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
		}
		key := "login_" + req.Username
		val, err := rdb.Get(ctx, key).Result()
		if err == redis.Nil {
			return c.Status(401).JSON(fiber.Map{"error": "User not found"})
		} else if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Redis error"})
		}
		var user User
		if err := json.Unmarshal([]byte(val), &user); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Data error"})
		}

		h := sha1.New()
		h.Write([]byte(req.Password))
		hashed := hex.EncodeToString(h.Sum(nil))
		if hashed != user.Password {
			return c.Status(401).JSON(fiber.Map{"error": "Wrong password"})
		}
		return c.JSON(fiber.Map{"message": "Login success", "realname": user.RealName, "email": user.Email})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	app.Listen(":" + port)
}
