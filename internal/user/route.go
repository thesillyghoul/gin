package user

import (
	"github.com/gin-gonic/gin"

	"github.com/thesillyghoul/template/internal/middleware"
	"github.com/thesillyghoul/template/pkg/token"
)

func RegisterRoutes(rg *gin.RouterGroup, tm *token.Manager, h *Handler) {
	rg.Use(middleware.Authentication(tm))

	rg.GET("/:username", h.GetProfile)
	rg.PUT("/", h.UpdateProfile)
	rg.DELETE("/", h.DeleteProfile)
	rg.PATCH("/", h.ChangePassword)
}
