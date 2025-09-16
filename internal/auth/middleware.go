package auth

import (
	"github.com/golang-jwt/jwt/v4"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

// JWTMiddleware creates a new JWT middleware with the provided secret key
func JWTMiddleware(secret string) echo.MiddlewareFunc {
	config := echojwt.Config{
		NewClaims:     func(c echo.Context) jwt.Claims {
			return new(JWTClaims)
		},
		SigningKey: []byte(secret),
	}
	return echojwt.WithConfig(config)
}
