package middleware

import (
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Auth(jwks keyfunc.Keyfunc, issuer string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or invalid authorization header",
			})
			return
		}

		claims := &AccessTokenClaims{}

		token, err := jwt.ParseWithClaims(
			strings.TrimSpace(parts[1]),
			claims,
			jwks.Keyfunc,
			jwt.WithValidMethods([]string{"ES256"}),
			jwt.WithIssuer(issuer),
			jwt.WithAudience("authenticated"),
		)

		if err != nil || token == nil ||
			!token.Valid || claims.Subject == "" {

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			return
		}

		switch claims.UserRole {
		case "participant", "committee", "admin":
		default:
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or missing user role",
			})
			return
		}

		c.Set("userID", claims.Subject)
		c.Set("userRole", claims.UserRole)
		c.Set("jwtClaims", claims)

		c.Next()
	}
}
