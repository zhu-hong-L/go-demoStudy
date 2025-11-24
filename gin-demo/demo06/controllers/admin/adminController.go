package admin

import (
	"demo06/controllers/base"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"path"
)

type AdminController struct {
	base.BaseController
}

func (ac AdminController) Index(c *gin.Context) {
	username, _ := c.Get("username")
	fmt.Println(username)

	v, _ := username.(string)
	c.String(http.StatusOK, "admin index"+v)
	// ac.BaseController.Success(c, &gin.H{
	// 	"msg": "admin index",
	// })
}
func (ac AdminController) Login(c *gin.Context) {
	c.String(http.StatusOK, "admin login")
}

func (ac AdminController) List(c *gin.Context) {
	c.String(http.StatusOK, "admin list")
}

// 文件上传演示
func (ac AdminController) UserAdd(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/userAdd.html", nil)
}

// 文件上传
func (ac AdminController) DoUpload(c *gin.Context) {
	username := c.Param("username")

	form, err := c.MultipartForm()
	if err != nil {
		fmt.Println(err)
	}
	files:= form.File["face[]"]
	for _, file := range files {
		
		dst := path.Join("./static/upload/", file.Filename)
		if err == nil {
			c.SaveUploadedFile(file, dst)
		}
	}
c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"code":     http.StatusOK,
		"username": username,
	})

	// face, err := c.FormFile("face")
	// file := face.Filename
	// dst := path.Join("./static/upload/", file)
	// if err == nil {

	// 	c.SaveUploadedFile(face, dst)
	// }

	// // file, _ := c.FormFile("file")
	// // c.SaveUploadedFile(file, "./static/upload/"+file.Filename)
	// // c.String(http.StatusOK, "上传成功")
	
}

func (ac AdminController) UserEdit(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/userEdit.html", nil)
}
func (ac AdminController) DoEdit(c *gin.Context) {
	username := c.PostForm("username")

	face1, err := c.FormFile("face1")
	file1 := face1.Filename
	dst1 := path.Join("./static/upload/", file1)
	if err == nil {

		c.SaveUploadedFile(face1, dst1)
	}
	face2, err := c.FormFile("face2")
	file2 := face2.Filename
	dst2 := path.Join("./static/upload/", file2)
	if err == nil {
		c.SaveUploadedFile(face2, dst2)
	}

	ac.BaseController.Success(c, &gin.H{
		"msg": "admin edit",
		"username": username,
		"dst1": dst1,
		"dst2": dst2,
	})

}

