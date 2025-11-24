package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)
func InitMiddleware(c *gin.Context) {
	fmt.Println(time.Now())
	c.Set("username","张三")
	fmt.Println(c.Request.URL)
}