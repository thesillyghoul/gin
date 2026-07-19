package auth

import (
	"github.com/gin-gonic/gin"

	"github.com/thesillyghoul/template/internal/middleware"
	"github.com/thesillyghoul/template/pkg/token"
)

func RegisterRoutes(rg *gin.RouterGroup, tm *token.Manager, h *Handler) {
	rg.POST("/register", h.Register)
	rg.POST("/login", h.Login)
	rg.POST("/refresh", h.Refresh)
	rg.POST("/logout", middleware.Authentication(tm), h.Logout)
}
