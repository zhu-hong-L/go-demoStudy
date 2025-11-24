package router

import (
	"demo06/controllers/api"

	"github.com/gin-gonic/gin"
)



func ApiRouterInit(r *gin.Engine) {
	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/", api.ApiController{}.Index)

		apiGroup.GET("/list", api.ApiController{}.List)

		apiGroup.GET("/detail", api.ApiController{}.Detail)

		apiGroup.GET("/login", api.ApiController{}.Login)
	}
}