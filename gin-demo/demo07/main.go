package main

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func UnixToTime(timestamp int64) string {
	t := time.Unix(int64(timestamp), 0)
	return t.Format("2006-01-02 15:04:05")
}
func InitMiddlewareOne(c *gin.Context) {
	fmt.Println("这是一个中间件-One")
	c.Next()
	fmt.Println("中间件One执行完毕")
}
func InitMiddlewareTwo(c *gin.Context) {
	fmt.Println("这是一个中间件-Two")
	c.Next()
	fmt.Println("中间件Two执行完毕")
}

func InitMiddlewareThree(c *gin.Context) {
	fmt.Println("这是一个中间件-Three")
	c.Next()
	fmt.Println("中间件Three执行完毕")
}

func main() {

	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": UnixToTime,
	})
	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")
	r.Use(InitMiddlewareThree)



	r.GET("/",InitMiddlewareOne,InitMiddlewareTwo,func(c *gin.Context) {
		fmt.Println("这是一个首页")
		c.String(http.StatusOK, "首页")
	})

	r.GET("/news", func(c *gin.Context) {
		c.HTML(http.StatusOK, "default/news.html", gin.H{
			"title": "新闻列表",
		})
	})

	if err := r.Run(":8000"); err != nil {
		panic(err)
	}

}
