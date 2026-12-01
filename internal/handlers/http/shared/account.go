package shared

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainshared "growth-tracker/internal/domain/shared"
)

func RequireAccount(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	scope := authkit.ScopeFrom(c.Request.Context())
	if scope.UserID == "" || scope.IsImpersonated {
		Write(c, http.StatusForbidden, "gunakan akun sendiri")
		c.Abort()
		return
	}
	c.Next()
}

func UserID(c *gin.Context) string {
	return authkit.ScopeFrom(c.Request.Context()).UserID
}

func PathID(c *gin.Context, key string) (string, bool) {
	id, err := uuid.Parse(c.Param(key))
	if err != nil {
		Write(c, http.StatusNotFound, domainshared.ErrNotFound.Error())
		return "", false
	}
	return id.String(), true
}

func Bind(c *gin.Context, input any) bool {
	if err := c.ShouldBindJSON(input); err != nil {
		Write(c, http.StatusBadRequest, domainshared.ErrInvalid.Error())
		return false
	}
	return true
}

func Respond(c *gin.Context, status int, value any, err error) {
	switch {
	case err == nil && status == http.StatusNoContent:
		c.Status(status)
	case err == nil:
		c.JSON(status, gokit.Response(status, http.StatusText(status), gokit.RequestID(c), value))
	case errors.Is(err, domainshared.ErrNotFound):
		Write(c, http.StatusNotFound, domainshared.ErrNotFound.Error())
	case errors.Is(err, domainshared.ErrInvalid):
		Write(c, http.StatusBadRequest, domainshared.ErrInvalid.Error())
	default:
		// Database errors can contain submitted names, dates or record values.
		Log(c, http.StatusInternalServerError, "HTTP", "request failed", errors.New("storage operation failed"))
		Write(c, http.StatusInternalServerError, "")
	}
}
