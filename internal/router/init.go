package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func New() *gin.Engine {
	r := gin.Default()

	r.LoadHTMLGlob("web/templates/*")
	r.Static("/static", "web/static")

	r.GET("/", func(c *gin.Context) {
		switch c.NegotiateFormat(gin.MIMEHTML, gin.MIMEJSON) {
		case gin.MIMEJSON:
			c.JSON(http.StatusOK, gin.H{"message": "Welcome to API Interface"})
		default:
			c.HTML(http.StatusOK, "index.tmpl", gin.H{
				"title":   "Home Page",
				"message": "Welcome to Home Page",
			})
		}
	})

	r.NoRoute(func(c *gin.Context) {
		switch c.NegotiateFormat(gin.MIMEHTML, gin.MIMEJSON) {
		case gin.MIMEJSON:
			c.JSON(http.StatusNotFound, gin.H{"message": "Endpoint Not Found"})
		default:
			c.HTML(http.StatusNotFound, "index.tmpl", gin.H{
				"title":   "Page Not Found",
				"message": "Page Not Found",
			})
		}
	})

	return r
}
