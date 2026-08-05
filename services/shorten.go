package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Shortener handles URL shortening operations
type Shortener struct {
	rdb        *redis.Client
	baseURL    string
	codeLength int
}

// NewShortener creates a shorterner with the given Redis client
func NewShortener(rdb *redis.Client, baseURL string, codeLength int) *Shortener {
	return &Shortener{
		rdb:        rdb,
		baseURL:    baseURL,
		codeLength: codeLength, // 64^7 = 4 trillion possible codes
	}
}

// generateCode creates a random URL-safe code
func (s *Shortener) generateCode() (string, error) {
	// Generate random bytes
	bytes := make([]byte, s.codeLength)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("Failed to generate random bytes: %w", err)
	}

	// Encode to URL-safe base64, trim padding and truncate
	code := base64.URLEncoding.EncodeToString(bytes)
	return code[:s.codeLength], nil
}

// Shorten creates a short URL for the given long URL
func (s *Shortener) Shorten(ctx context.Context, longURL string, ttl time.Duration) (string, error) {
	// Try up to 5 times to find an unused code
	for i := 0; i < 5; i++ {
		code, err := s.generateCode()
		if err != nil {
			return "", err
		}

		key := fmt.Sprintf("url:%s", code)

		// Use SET with NX to avoid overwriting existing codes
		// This is atomic and includes the TTL in the same command
		set, err := s.rdb.SetNX(ctx, key, longURL, ttl).Result()
		if err != nil {
			return "", fmt.Errorf("Redis error: %w", err)
		}

		if set {
			// Successfully stored, return the short URL
			return fmt.Sprintf("%s/%s", s.baseURL, code), nil
		}
	}

	return "", errors.New("Failed to generate unique code after 5 attempts")
}

// ResolveAndTrack returns the URL and increments the click counter
func (s *Shortener) ResolveAndTrack(ctx context.Context, code string) (string, error) {
	longURL, err := s.Resolve(ctx, code)
	if err != nil {
		return "", err
	}

	statsKey := fmt.Sprintf("stats:%s", code)

	if err := s.rdb.Incr(ctx, statsKey).Err(); err != nil {
		return "", fmt.Errorf("Redis error: %w", err)
	}

	return longURL, nil
}

// Resolve returns the original URL from a short code
func (s *Shortener) Resolve(ctx context.Context, code string) (string, error) {
	key := fmt.Sprintf("url:%s", code)

	longURL, err := s.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", errors.New("Short URL not found")
	}

	if err != nil {
		return "", fmt.Errorf("Redis error: %w", err)
	}

	return longURL, nil
}

// GetStats returns click count for a short code
func (s *Shortener) GetStats(ctx context.Context, code string) (int64, error) {
	statsKey := fmt.Sprintf("stats:%s", code)

	count, err := s.rdb.Get(ctx, statsKey).Result()
	if err == redis.Nil {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	var clicks int64
	fmt.Sscanf(count, "%d", &clicks)
	return clicks, nil
}
