package index

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type DefaultController struct {
	
}

func (dc DefaultController) Index (c *gin.Context) {
	c.SetCookie("username", "张三", 3600, "/", "localhost", false, true)

			c.HTML(http.StatusOK, "default/index.html",gin.H{
				"title": "首页",
			})
		}
func (dc DefaultController) News (c *gin.Context) {
	// 获取cookie
	username, err := c.Cookie("username")
	if err != nil {
		username = "未登录"
	}
			c.String(http.StatusOK, "username +"+ username)
		}

func (dc DefaultController)About (c *gin.Context) {
	username, err := c.Cookie("username")
	if err != nil {
		username = "未登录"
	}
			c.String(http.StatusOK, "username+"+username+" 我是一个关于页面")
		}

func (dc DefaultController)Contact (c *gin.Context) {

			c.String(http.StatusOK, "我是一个联系页面")

		}
		
