package main

import (
	"fmt"
	"net/http"
	"text/template"
	"time"

	"github.com/gin-gonic/gin"
)

type person struct {
	Name    string
	Age     int
	Address string
	Phone   string
	Bobby   []string
}
func UnixToTime(timestamp int64) string {
	t := time.Unix(int64(timestamp),0)
	return t.Format("2006-01-02 15:04:05")
}

func main() {
	r := gin.Default()
	r.SetFuncMap(template.FuncMap{
		"UnixToTime":UnixToTime,
	})
	r.LoadHTMLGlob("templates/**/*")
	r.Static("/static","./static")

	r.GET("/jsonp", func(c *gin.Context) {
		p := person{
			Name:    "张三",
			Age:     18,
			Address: "中国",
			Phone:   "13800000000",
			Bobby:   []string{"篮球", "足球"},
		}
		c.JSONP(http.StatusOK, p)
	})
	r.GET("/xml", func(c *gin.Context) {
		c.XML(http.StatusOK, gin.H{
			"code":    http.StatusOK,
			"message": "你好，golang ，我是一个xml文件",
		})
	})

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "default/goods.html", gin.H{
			"title": "我是前段首页数据",
			"score": 99,
			"hobby": []string{"篮球", "足球", "排球"},
			"newsList": []interface{}{
				person{
					Name:    "张三",
					Age:     18,
					Address: "中国",
					Phone:   "13800000000",
					Bobby:   []string{"篮球", "足球"},
				},
				person{
					Name:    "李四",
					Age:     20,
					Address: "中国",
					Phone:   "13800000000",
					Bobby:   []string{"篮球", "羽毛球"},
				},
			},
			"testSlice":[]string{},
			"news": person{
					Name:    "王五",
					Age:     20,
					Address: "中国",
					Phone:   "13800000000",
					Bobby:   []string{"篮球", "羽毛球"},
				},
			"date": time.Now().Unix(),
		})
	})
	r.GET("/news", func(c *gin.Context) {
		c.HTML(http.StatusOK, "default/news.html", gin.H{
			"title": "我是前段渲染数据",
		})
	})
	//后台页面渲染
	r.GET("/admin/goods", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/goods.html", gin.H{
			"title": "我是后台首页数据",
		})
	})
	r.GET("/admin/news", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/news.html", gin.H{
			"title": "我是后台渲染数据",
		})
	})

	if err := r.Run(":8000"); err != nil {
		fmt.Printf("startup service failed, err:%v\n", err)
	}
}
