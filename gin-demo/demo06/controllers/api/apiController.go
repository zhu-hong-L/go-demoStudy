package api

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type ApiController struct {
	
}

func (apc ApiController) Index (c *gin.Context) {
			c.String(http.StatusOK, "api index")
		}
func (apc ApiController) Detail (c *gin.Context) {
			c.String(http.StatusOK, "api detail")
		}
func (	apc ApiController) Login (c *gin.Context) {
			c.String(http.StatusOK, "api login")
		}

func (apc ApiController)List (c *gin.Context) {
			c.String(http.StatusOK, "api list")
		}
