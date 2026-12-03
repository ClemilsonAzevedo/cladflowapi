package middleware

import (
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

const (
	userRateLimitPerMinute    int64 = 100
	academyRateLimitPerMinute int64 = 500
	rateLimitWindowTTL              = 2 * time.Minute
	rateLimitContextTimeout         = 500 * time.Millisecond
)

type rateLimitBucket struct {
	Name       string
	Identifier string
	Limit      int64
	Key        string
}

func RateLimit(redisClient *redis.Client, tokenVerifier TokenVerifier) fiber.Handler {
	if redisClient == nil {
		return func(c fiber.Ctx) error { return c.Next() }
	}

	return func(c fiber.Ctx) error {
		userID := userRateLimitIdentifier(c, tokenVerifier)
		buckets := []rateLimitBucket{{
			Name: "user", Identifier: userID, Limit: userRateLimitPerMinute, Key: buildRateLimitKey("user", userID),
		}}

		if academyID := academyRateLimitIdentifier(c); academyID != "" {
			buckets = append(buckets, rateLimitBucket{
				Name: "academy", Identifier: academyID, Limit: academyRateLimitPerMinute, Key: buildRateLimitKey("academy", academyID),
			})
		}

		for _, bucket := range buckets {
			remaining, exceeded, err := consumeRateLimitBucket(redisClient, bucket)
			if err != nil {
				return c.Next()
			}
			setRateLimitHeaders(c, bucket.Name, bucket.Limit, remaining)
			if exceeded {
				c.Set(fiber.HeaderRetryAfter, strconv.Itoa(secondsUntilNextMinute()))
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error": "rate limit exceeded", "scope": bucket.Name, "limit": bucket.Limit, "window": "1m", "identifier": bucket.Identifier,
				})
			}
		}
		return c.Next()
	}
}

func consumeRateLimitBucket(redisClient *redis.Client, bucket rateLimitBucket) (int64, bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), rateLimitContextTimeout)
	defer cancel()

	pipe := redisClient.Pipeline()
	countCmd := pipe.Incr(ctx, bucket.Key)
	pipe.Expire(ctx, bucket.Key, rateLimitWindowTTL)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, false, errors.Join(errors.New("consume rate limit bucket"), err)
	}

	count := countCmd.Val()
	remaining := bucket.Limit - count
	if remaining < 0 {
		remaining = 0
	}

	return remaining, count > bucket.Limit, nil
}

func userRateLimitIdentifier(c fiber.Ctx, tokenVerifier TokenVerifier) string {
	if value := strings.TrimSpace(localString(c, "user_id")); value != "" {
		return value
	}
	authHeader := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
	if token := bearerToken(authHeader); token != "" {
		if userID, _, _, err := tokenVerifier.ParseAccess(token); err == nil {
			if value := strings.TrimSpace(userID); value != "" {
				return value
			}
		}
	}
	return c.IP()
}

func academyRateLimitIdentifier(c fiber.Ctx) string {
	if value := strings.TrimSpace(localString(c, "academy_id")); value != "" {
		return value
	}
	return strings.TrimSpace(c.Get("X-Academy-ID"))
}

func localString(c fiber.Ctx, key string) string {
	value := c.Locals(key)
	if value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case []byte:
		return string(typed)
	default:
		return ""
	}
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}

func buildRateLimitKey(scope, identifier string) string {
	minuteBucket := time.Now().UTC().Format("200601021504")
	encodedIdentifier := base64.RawURLEncoding.EncodeToString([]byte(identifier))
	return "ratelimit:" + scope + ":" + minuteBucket + ":" + encodedIdentifier
}

func secondsUntilNextMinute() int {
	now := time.Now().UTC()
	nextMinute := now.Truncate(time.Minute).Add(time.Minute)
	return int(nextMinute.Sub(now).Seconds()) + 1
}

func setRateLimitHeaders(c fiber.Ctx, scope string, limit, remaining int64) {
	prefix := "X-RateLimit-" + scopeHeaderName(scope)
	c.Set(prefix+"-Limit", strconv.FormatInt(limit, 10))
	c.Set(prefix+"-Remaining", strconv.FormatInt(remaining, 10))
	c.Set(prefix+"-Window", "60")
}

func scopeHeaderName(scope string) string {
	if scope == "academy" {
		return "Academy"
	}
	return "User"
}
