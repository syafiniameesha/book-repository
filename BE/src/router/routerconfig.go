package router

import (
	"bytes"
	"net/http"

	"bookrepository/src/dto"

	"golang.org/x/exp/slices"

	"github.com/gin-gonic/gin"
)

// 跨域设置
func Roc() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowedOrigins := []string{
			"http://localhost:5173",
		}

		origin := c.Request.Header.Get("Origin")
		if origin != "" && slices.Contains(allowedOrigins, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			c.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Max-Age", "86400")
		}

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// middleware
func Filter() gin.HandlerFunc {
    return func(c *gin.Context) {
        method := c.Request.Method

        if method != "POST" && method != "GET" &&
            method != "PUT" && method != "DELETE" {
            c.JSON(http.StatusMethodNotAllowed, dto.FailCode(405))
            c.Abort()
            return
        }

        c.Next()
    }
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func Recovery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			// log.Logger.Error("gin catch error: ", log.Any("gin catch error: ", r))
			c.JSON(http.StatusOK, dto.Fail("Connection failed"))
		}
	}()
	c.Next()
}
