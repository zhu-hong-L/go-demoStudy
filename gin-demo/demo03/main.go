package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)
func main(){

	// 创建一个默认的路由引擎
	r := gin.Default()
	// 定义一个GET路由，路径为"/ping"
	r.GET("/ping",func(c *gin.Context){
	// 	c.JSON(http.StatusOK,gin.H{
	// 		"message":"pong",
	// })
	c.String(http.StatusOK,"%v","你好，golang")
	})
	r.GET("/hello",func(c *gin.Context){
		c.String(http.StatusOK,"%v","hello golang")
		})

	r.POST("Add",func(c *gin.Context){
		c.String(http.StatusOK,"%v","我是post发送的请求")
	})

	// 启动HTTP服务，默认在0.0.0.0:8080启动
	if err := r.Run(":8000"); err != nil {

		fmt.Printf("startup service failed, err:%v\n", err)

	}
	

}