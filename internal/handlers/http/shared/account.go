package shared

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zazhedho/authkit"
)

const notFoundDetail = "data tidak ditemukan"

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
		Write(c, http.StatusNotFound, notFoundDetail)
		return "", false
	}
	return id.String(), true
}

func ScopeAll(c *gin.Context) (all, ok bool) {
	switch c.Query("scope") {
	case "":
		return false, true
	case "all":
		return true, true
	default:
		Write(c, http.StatusBadRequest, "periksa kembali data yang diisi")
		return false, false
	}
}
