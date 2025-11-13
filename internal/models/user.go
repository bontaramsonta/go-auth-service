package models

import (
	"context"
	"fmt"

	"github.com/bontaramsonta/auth-service/internal/redis"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// HashPassword generates a bcrypt hash
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword compares plain vs hashed
func CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Save user to Redis
func (u *User) Save() error {
	key := fmt.Sprintf("user:%s", u.Email)
	return redis.Client.HSet(context.Background(), key, map[string]any{"email": u.Email, "password": u.Password}).Err()
}

// Fetch user by email
func GetUserByEmail(email string) (*User, error) {
	key := fmt.Sprintf("user:%s", email)
	vals, err := redis.Client.HGetAll(context.Background(), key).Result()
	if err != nil || len(vals) == 0 {
		return nil, fmt.Errorf("user not found")
	}

	return &User{
		Email:    vals["email"],
		Password: vals["password"],
	}, nil
}
