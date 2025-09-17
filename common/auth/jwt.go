package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// Auth Token Claims Data
type UserAuthClaims struct {
	UserID   uint   `json:"userId"`
	UserName string `json:"username"`
	IsAdmin  bool   `json:"isAdmin"`
	jwt.RegisteredClaims
}

// Generate Jwt Auth Token using userID, username, isAdmin and secretKey.
// Set Expiration Time 24 hours from now.
// Using github.com/golang-jwt/jwt/v5 lib.
func GenerateToken(userID uint, username string, isAdmin bool, secretKey []byte) (string, error) {
	expirationTime := jwt.NewNumericDate(time.Now().Add(24 * time.Hour))

	claims := UserAuthClaims{
		UserID:   userID,
		UserName: username,
		IsAdmin:  isAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "user-service",
			ExpiresAt: expirationTime,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// Parse token string back to Claims Object.
// For easy claims data access.
func ParseToken(tokenString string, secretKey []byte) (*UserAuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &UserAuthClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*UserAuthClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrInvalidKey
}

// Middleware to check and parse access token when the app receive a request.
// Send error if token is empty or cannot parse.
// Parse string token into claims object.
func JWTMiddleware(key []byte) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if len(authHeader) == 0 {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authorization header is required")
			}
			if !strings.HasPrefix(authHeader, "Bearer ") {
				return echo.NewHTTPError(http.StatusUnauthorized, "invalid token format. Use Bearer <token>.")
			}
			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := ParseToken(tokenString, key)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "token cannot be empty")
			}
			c.Set("claims", claims)
			return next(c)
		}
	}
}

// Middleware to check is Admin boolean from claims object.
func AdminRequired(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		claims, ok := c.Get("claims").(*UserAuthClaims)
		if !ok || !claims.IsAdmin {
			return echo.NewHTTPError(http.StatusForbidden, "admin access required")
		}
		return next(c)
	}
}

// For testing claims access.
func IsAdmin(c echo.Context) bool {
	claims, ok := c.Get("claims").(*UserAuthClaims)
	if !ok || !claims.IsAdmin {
		return false
	}
	return true
}
