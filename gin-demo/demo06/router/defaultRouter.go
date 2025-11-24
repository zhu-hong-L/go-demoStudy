package router

import (
	"demo06/controllers/index"

	"github.com/gin-gonic/gin"
)


func DefaultRouterInit(r *gin.Engine) {

	defaultGroup := r.Group("/")
	{
		defaultGroup.GET("/", index.DefaultController{}.Index)
		defaultGroup.GET("/news", index.DefaultController{}.News)
		defaultGroup.GET("/about", index.DefaultController{}.About)
		defaultGroup.GET("/contact",index.DefaultController{}.Contact)
	}

}