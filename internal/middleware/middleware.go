package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kheav-kienghok/task_board/internal/database"
	"github.com/kheav-kienghok/task_board/internal/models"
	"github.com/kheav-kienghok/task_board/internal/tokens"
)

type contextKey string

const UserContextKey = contextKey("userKey")

type UserMiddleware struct {
	db *database.Database
}

// NewUserMiddleware creates a new user middleware instance
func NewUserMiddleware() *UserMiddleware {
	return &UserMiddleware{
		db: database.GlobalDB,
	}
}

// GinAuthenticate is the authentication middleware for Gin
func (um *UserMiddleware) GinAuthenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Add("Vary", "Authorization")

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// No token, continue as anonymous user
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid Authorization Header format. Use: Bearer <token>",
				"status":  "error",
			})
			c.Abort()
			return
		}

		token := parts[1]

		// Validate token
        userData, err := tokens.ValidateToken(token)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{
                "message": "Invalid or expired token",
                "status":  "error",
            })
            c.Abort()
            return
        }

        // ✅ Create models.User from token data (no DB query)
        user := &models.User{
            ID:       userData.ID,
            Username: userData.Username,
            Email:    userData.Email,
            // Note: Password is not included for security
        }

		// Set user in context
		c.Set(string(UserContextKey), user)
		c.Next()
	}
}

// GinRequireUser ensures that user is logged in
func (um *UserMiddleware) GinRequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		userI, exists := c.Get(string(UserContextKey))
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Authentication required. Please provide a valid token",
				"status":  "error",
			})
			c.Abort()
			return
		}

		user, ok := userI.(*models.User)
		if !ok || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid user context",
				"status":  "error",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetCurrentUser retrieves the current authenticated user from context
func GetCurrentUser(c *gin.Context) (*models.User, error) {
	username, exists := c.Get(string(UserContextKey))
	if !exists {
		return nil, errors.New("user not found in context")
	}

	user, ok := username.(*models.User)
	if !ok {
		return nil, errors.New("invalid user type in context")
	}

	return user, nil
}