// Package middleware provides HTTP middleware for the Harnasuraya platform.
package middleware

import (
	"net/http"
	"slices"

	"github.com/labstack/echo/v4"
)

// RLSMiddleware enforces Row-Level Security based on tenant access
func RLSMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authCtx := GetAuthContext(c)
			if authCtx == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
			}

			// Extract tenant from path or query parameter
			requestedTenant := c.Param("school_id")
			if requestedTenant == "" {
				requestedTenant = c.QueryParam("tenant_id")
			}

			// If no tenant specified, continue (for list endpoints that filter by auth)
			if requestedTenant == "" {
				c.Set("tenant_filter", authCtx.TenantIDs)
				return next(c)
			}

			// Enforce tenant boundary
			if !slices.Contains(authCtx.TenantIDs, requestedTenant) {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error":   "tenant_access_denied",
					"message": "Your credentials are not authorized for this school",
				})
			}

			// Inject tenant filter into context for repository layer
			c.Set("tenant_filter", []string{requestedTenant})

			return next(c)
		}
	}
}

// ScopeMiddleware checks if the auth context has required scopes
func ScopeMiddleware(requiredScopes ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authCtx := GetAuthContext(c)
			if authCtx == nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "unauthorized",
				})
			}

			for _, scope := range requiredScopes {
				if !authCtx.HasScope(scope) {
					return c.JSON(http.StatusForbidden, map[string]string{
						"error":          "insufficient_scope",
						"required_scope": scope,
					})
				}
			}

			return next(c)
		}
	}
}

// GetTenantFilter retrieves the tenant filter from context
func GetTenantFilter(c echo.Context) []string {
	if filter, ok := c.Get("tenant_filter").([]string); ok {
		return filter
	}
	return nil
}
