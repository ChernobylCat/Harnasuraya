// Package middleware provides HTTP middleware for the Harnasuraya platform.
package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// BillingMiddleware handles credit deduction for usage-based billing
type BillingMiddleware struct {
	redis      *redis.Client
	streamName string
}

// NewBillingMiddleware creates a new billing middleware
func NewBillingMiddleware(rdb *redis.Client) *BillingMiddleware {
	return &BillingMiddleware{
		redis:      rdb,
		streamName: "billing_events",
	}
}

// DeductCredit returns a middleware that deducts credits for API calls
func (b *BillingMiddleware) DeductCredit(endpoint string, cost int) echo.MiddlewareFunc {
	// Lua script for atomic check-and-deduct
	deductScript := redis.NewScript(`
		local balance = tonumber(redis.call('GET', KEYS[1]) or 0)
		local cost = tonumber(ARGV[1])
		if balance >= cost then
			redis.call('DECRBY', KEYS[1], cost)
			return balance - cost
		else
			return -1
		end
	`)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authCtx := GetAuthContext(c)
			if authCtx == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
			}

			// Only apply credit deduction for API Key auth (developers)
			if authCtx.DeveloperID == "" {
				return next(c)
			}

			creditKey := fmt.Sprintf("credits:%s", authCtx.DeveloperID)

			// Atomic check-and-deduct
			result, err := deductScript.Run(
				c.Request().Context(),
				b.redis,
				[]string{creditKey},
				cost,
			).Int()

			if err != nil {
				return c.JSON(http.StatusInternalServerError, map[string]string{
					"error": "billing_error",
				})
			}

			if result < 0 {
				return c.JSON(http.StatusPaymentRequired, map[string]string{
					"error":     "insufficient_credits",
					"message":   "Please top up your account",
					"topup_url": "https://dashboard.harnasuraya.io/billing",
				})
			}

			// Log to Redis Stream for async processing
			b.logUsage(c.Request().Context(), authCtx.DeveloperID, endpoint, cost, result)

			// Add remaining balance to response header
			c.Response().Header().Set("X-Credits-Remaining", fmt.Sprintf("%d", result))

			return next(c)
		}
	}
}

// logUsage logs the API usage to Redis Stream for async billing
func (b *BillingMiddleware) logUsage(ctx context.Context, developerID, endpoint string, cost, remaining int) {
	b.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: b.streamName,
		Values: map[string]interface{}{
			"developer_id": developerID,
			"endpoint":     endpoint,
			"cost":         cost,
			"remaining":    remaining,
		},
	})
}

// RateLimitMiddleware applies rate limiting based on API key
type RateLimitMiddleware struct {
	redis *redis.Client
}

// NewRateLimitMiddleware creates a new rate limiter
func NewRateLimitMiddleware(rdb *redis.Client) *RateLimitMiddleware {
	return &RateLimitMiddleware{redis: rdb}
}

// Limit returns a middleware that enforces rate limits
func (r *RateLimitMiddleware) Limit(requestsPerMinute int) echo.MiddlewareFunc {
	// Sliding window rate limiter using Redis
	rateLimitScript := redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		
		-- Remove old entries
		redis.call('ZREMRANGEBYSCORE', key, 0, now - window)
		
		-- Count current requests
		local count = redis.call('ZCARD', key)
		
		if count < limit then
			redis.call('ZADD', key, now, now .. '-' .. math.random())
			redis.call('EXPIRE', key, window)
			return limit - count - 1
		else
			return -1
		end
	`)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authCtx := GetAuthContext(c)
			if authCtx == nil {
				return next(c)
			}

			var identifier string
			if authCtx.DeveloperID != "" {
				identifier = "dev:" + authCtx.DeveloperID
			} else {
				identifier = "user:" + authCtx.UserID
			}

			key := fmt.Sprintf("ratelimit:%s", identifier)
			windowSec := 60

			result, err := rateLimitScript.Run(
				c.Request().Context(),
				r.redis,
				[]string{key},
				requestsPerMinute,
				windowSec,
				c.Request().Context().Value("request_time"),
			).Int()

			if err != nil && err != redis.Nil {
				// Allow request on Redis error (fail open)
				return next(c)
			}

			if result < 0 {
				c.Response().Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
				c.Response().Header().Set("X-RateLimit-Remaining", "0")
				c.Response().Header().Set("Retry-After", "60")

				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error":       "rate_limit_exceeded",
					"retry_after": "60",
				})
			}

			c.Response().Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", requestsPerMinute))
			c.Response().Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result))

			return next(c)
		}
	}
}
