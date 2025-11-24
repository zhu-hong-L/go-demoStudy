package index

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type DefaultController struct {
	
}

func (dc DefaultController) Index (c *gin.Context) {
			c.HTML(http.StatusOK, "default/index.html",gin.H{
				"title": "首页",
			})
		}
func (dc DefaultController) News (c *gin.Context) {
			c.String(http.StatusOK, "我是一个新闻页面")
		}

func (dc DefaultController)About (c *gin.Context) {
			c.String(http.StatusOK, "我是一个关于页面")
		}

func (dc DefaultController)Contact (c *gin.Context) {

			c.String(http.StatusOK, "我是一个联系页面")

		}
		
