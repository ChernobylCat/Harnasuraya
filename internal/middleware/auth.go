// Package middleware provides HTTP middleware for the Harnasuraya platform.
package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/harnasuraya/platform/internal/auth"
)

// AuthContextKey is the key used to store auth context in echo.Context
const AuthContextKey = "auth_context"

// UnifiedAuthMiddleware handles both JWT and API Key authentication
func UnifiedAuthMiddleware(authSvc *auth.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			var authCtx *auth.AuthContext
			var err error

			// Check for API Key first (X-API-Key header)
			apiKey := c.Request().Header.Get("X-API-Key")
			if apiKey != "" {
				authCtx, err = authSvc.ValidateAPIKey(c.Request().Context(), apiKey)
				if err != nil {
					return c.JSON(http.StatusUnauthorized, map[string]string{
						"error":   "invalid_api_key",
						"message": err.Error(),
					})
				}
			} else {
				// Check for Bearer token
				authHeader := c.Request().Header.Get("Authorization")
				if authHeader == "" {
					return c.JSON(http.StatusUnauthorized, map[string]string{
						"error":   "missing_authentication",
						"message": "Provide either X-API-Key or Authorization header",
					})
				}

				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
					return c.JSON(http.StatusUnauthorized, map[string]string{
						"error":   "invalid_auth_header",
						"message": "Authorization header must be: Bearer <token>",
					})
				}

				authCtx, err = authSvc.ValidateJWT(c.Request().Context(), parts[1])
				if err != nil {
					return c.JSON(http.StatusUnauthorized, map[string]string{
						"error":   "invalid_token",
						"message": err.Error(),
					})
				}
			}

			// Check expiration
			if authCtx.IsExpired() {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error":   "token_expired",
					"message": "Authentication has expired",
				})
			}

			// Store auth context for downstream handlers
			c.Set(AuthContextKey, authCtx)

			return next(c)
		}
	}
}

// GetAuthContext retrieves the auth context from echo.Context
func GetAuthContext(c echo.Context) *auth.AuthContext {
	if authCtx, ok := c.Get(AuthContextKey).(*auth.AuthContext); ok {
		return authCtx
	}
	return nil
}
