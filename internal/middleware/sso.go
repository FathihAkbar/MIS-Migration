package middleware

import (
	"mis-content-service/pkg/response"

	"github.com/gin-gonic/gin"
)

const CtxUserNIK = "user_nik"

func SSO() gin.HandlerFunc {
	return func(c *gin.Context) {
		nik := c.GetHeader("X-NIK")
		if nik == "" {
			nik = "00000000"
		}
		c.Set(CtxUserNIK, nik)
		c.Next()
	}
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			response.Unauthorized(c)
			return
		}
		c.Next()
	}
}