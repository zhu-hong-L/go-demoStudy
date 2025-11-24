package base

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type BaseController struct {
}

// Success 返回成功响应
func (bc BaseController) Success(c *gin.Context, message *gin.H) {
	bc.SuccessWithData(c, message, gin.H{})
}

// SuccessWithData 返回带数据的成功响应
func (bc BaseController) SuccessWithData(c *gin.Context, message *gin.H, data interface{}) {
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  *message,
		"data": data,
	})
}

// Fail 返回失败响应
func (bc BaseController) Fail(c *gin.Context) {
	bc.FailWithData(c, "失败", gin.H{}, http.StatusBadRequest)
}

// FailWithData 返回带数据的失败响应
func (bc BaseController) FailWithData(c *gin.Context, message string, data interface{}, statusCode int) {
	c.JSON(statusCode, gin.H{
		"code": statusCode,
		"msg":  message,
		"data": data,
	})
}
