package router

import "github.com/gin-gonic/gin"
import (
	"demo06/controllers/admin"
	"demo06/middleware"
)

func AdminRouterInit(r *gin.Engine) {
	adminGroup := r.Group("/admin", middleware.InitMiddleware)
	{
		adminGroup.GET("/", admin.AdminController{}.Index)
		adminGroup.GET("/login", admin.AdminController{}.Login)
		adminGroup.GET("/list", admin.AdminController{}.List)
		//单个文件上传
		adminGroup.GET("/userAdd",admin.AdminController{}.UserAdd)
		adminGroup.POST("/user/doUpload",admin.AdminController{}.DoUpload)
		//多个文件上传
		adminGroup.GET("/userEdit",admin.AdminController{}.UserEdit)
		adminGroup.POST("/user/doEdit",admin.AdminController{}.DoEdit)
	}
}
