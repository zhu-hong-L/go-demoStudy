package main

// 获取get参数
// 获取post参数
// 动态路由
import (
	"fmt"
	"net/http"
	"text/template"
	"time"
	"encoding/xml"

	"github.com/gin-gonic/gin"
)

type person struct {
	Name    string
	Age     int
	Address string
	Phone   string
	Bobby   []string
}
type User struct {
	Username string `form:"username" json:"username"`
	Password string `form:"password" json:"password"`
	Age      int    `form:"age" json:"age"`
}

type Article struct {

	Title   string   `xml:"title"`
	Content string   `xml:"content"`
}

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

	r.GET("/", func(c *gin.Context) {
		username := c.Query("username")
		age := c.Query("age")
		page := c.DefaultQuery("page", "1")

		c.JSON(http.StatusOK, gin.H{
			"username": username,
			"age":      age,
			"page":     page,
		})
	})

	// 表单提交
	r.GET("/user", func(c *gin.Context) {
		c.HTML(http.StatusOK, "default/user.html", gin.H{
			"title": "用户注册",
		})
	})
	// 处理表单提交
	r.POST("/AddUser", func(c *gin.Context) {
		username := c.PostForm("username")
		password := c.PostForm("password")
		age := c.DefaultPostForm("age", "20")
		c.JSON(http.StatusOK, gin.H{
			"username": username,
			"password": password,
			"age":      age,
		})
	})
	// 表单提交,绑定结构体
	r.GET("/getUser", func(c *gin.Context) {
		user := &User{}
		if err := c.ShouldBind(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		}else {
			c.JSON(http.StatusOK, user)
		}
		
	})

	// xml 解析,xml获取数据
	r.GET("/xml",func(c *gin.Context){
		// 获取原始数据
		xmlSlice, _ :=c.GetRawData()
		article := &Article{}
		if err := xml.Unmarshal(xmlSlice, &article); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		}else {
			c.JSON(http.StatusOK, article)
		}
	})

	//动态路由
	r.GET("/list/:cid",func (c *gin.Context)  {
		cid := c.Param("cid")
		c.String(http.StatusOK,cid)
		
	})


	if err := r.Run(":8000"); err != nil {
		fmt.Printf("startup service failed, err:%v\n", err)
	}
}
