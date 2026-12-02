package response

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type successBody struct {
	StatusCode int `json:"status_code"`
	TotalRow   int `json:"total_row,omitempty"`
	Data       any `json:"data"`
}

type failedBody struct {
	StatusCode int    `json:"status_code"`
	Errors     string `json:"errors"`
}

var IsProduction bool

func Success(c *gin.Context, data any) {
	if data == nil {
		data = []any{}
	}
	c.JSON(http.StatusOK, successBody{StatusCode: 200, Data: data})
}

func ValidationError(c *gin.Context, errs map[string][]string) {
	c.JSON(http.StatusOK, successBody{StatusCode: 200, TotalRow: 422, Data: errs})
}

func NotFound(c *gin.Context) {
	c.JSON(http.StatusOK, successBody{StatusCode: 200, TotalRow: 404, Data: gin.H{"message": "data not found"}})
}

func Failed(c *gin.Context, err error) {
	log.Printf("[ERROR] %s %s: %v", c.Request.Method, c.FullPath(), err)
	msg := err.Error()
	if IsProduction {
		msg = "server error"
	}
	c.JSON(http.StatusInternalServerError, failedBody{StatusCode: 500, Errors: msg})
}

func Unauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"status_code": 401,
		"data":        "Session Expired !",
	})
}