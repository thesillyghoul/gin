package admin

import (
	"github.com/gin-gonic/gin"

	"github.com/thesillyghoul/template/internal/middleware"
	"github.com/thesillyghoul/template/pkg/token"
)

func RegisterRoutes(rg *gin.RouterGroup, tm *token.Manager, h *Handler) {
	rg.Use(
		middleware.Authentication(tm),
		middleware.Authorization("admin"),
	)

	rg.GET("/", h.GetUsers)
	rg.GET("/:id", h.GetUser)
	rg.POST("/", h.CreateUser)
	rg.PUT("/:id", h.UpdateUser)
	rg.DELETE("/:id", h.DeleteUser)
	rg.PATCH("/:id", h.ResetPassword)
}
