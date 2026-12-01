package middleware

import (
	"mis-content-service/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

// SSO middleware sederhana untuk development
// Nanti diganti dengan validasi SSO yang sebenarnya
func SSO() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil NIK dari header (sementara untuk dev)
		nik := c.GetHeader("X-NIK")
		if nik == "" {
			nik = "00000000" // default NIK untuk development
		}
		c.Set("nik", nik)
		c.Next()
	}
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, response.Error(401, "Unauthorized"))
			return
		}
		c.Next()
	}
}