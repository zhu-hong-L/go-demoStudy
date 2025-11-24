package main

//路由分组
//路由抽离
import (
	routers "demo06/router"
	"github.com/gin-gonic/gin"
	"html/template"
	"time"
)

func UnixToTime(timestamp int64) string {
	t := time.Unix(int64(timestamp), 0)
	return t.Format("2006-01-02 15:04:05")
}

func main() {
	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": UnixToTime,
	})
	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static", "./static")
	// 抽离路由
	routers.DefaultRouterInit(r)
	routers.ApiRouterInit(r)
	routers.AdminRouterInit(r)

	// defaultGroup := r.Group("/")
	// {
	// 	defaultGroup.GET("/", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "hello world 首页")
	// 	})
	// 	defaultGroup.GET("/news", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "我是一个新闻页面")
	// 	})
	// }

	// apiGroup := r.Group("/api")
	// {
	// 	apiGroup.GET("/", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "我是一个api接口")
	// 	})

	// 	apiGroup.GET("/list", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "api list")
	// 	})

	// 	apiGroup.GET("/detail", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "api detail")
	// 	})

	// 	apiGroup.GET("/login", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "api login")
	// 	})
	// }

	// adminGroup := r.Group("/admin")
	// {
	// 	adminGroup.GET("/", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "admin index")
	// 	})
	// 	adminGroup.GET("/login", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "admin login")
	// 	})
	// 	adminGroup.GET("/list", func(c *gin.Context) {
	// 		c.String(http.StatusOK, "admin list")
	// 	})
	// }

	if err := r.Run(":8000"); err != nil {
		panic(err)
	}

}
