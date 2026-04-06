package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/service"
	"github.com/wjh4sg/go-react-realworld/apps/api-go/internal/support"
)

const userIDKey = "currentUserID"

func OptionalAuth(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := authenticateRequest(c, svc); err != nil {
			respondAppError(c, err)
			c.Abort()
			return
		}
		c.Next()
	}
}

func RequireAuth(svc *service.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := authenticateRequest(c, svc); err != nil {
			respondAppError(c, err)
			c.Abort()
			return
		}
		if _, ok := CurrentUserID(c); !ok {
			respondAppError(c, support.NewBodyError(401, "missing authentication token"))
			c.Abort()
			return
		}
		c.Next()
	}
}

func CurrentUserID(c *gin.Context) (uint, bool) {
	value, ok := c.Get(userIDKey)
	if !ok {
		return 0, false
	}
	userID, ok := value.(uint)
	return userID, ok
}

func authenticateRequest(c *gin.Context, svc *service.Service) *support.AppError {
	header := c.GetHeader("Authorization")
	if header == "" {
		return nil
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return support.NewBodyError(401, "missing authentication token")
	}

	scheme := strings.ToLower(strings.TrimSpace(parts[0]))
	if scheme != "token" && scheme != "bearer" {
		return support.NewBodyError(401, "missing authentication token")
	}

	userID, err := svc.ParseToken(strings.TrimSpace(parts[1]))
	if err != nil {
		return support.NewBodyError(401, "invalid authentication token")
	}

	c.Set(userIDKey, userID)
	return nil
}

func respondAppError(c *gin.Context, err *support.AppError) {
	c.JSON(err.Status, err.Body)
}
