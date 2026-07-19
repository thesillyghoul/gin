package app

import (
	"github.com/thesillyghoul/template/internal/admin"
	"github.com/thesillyghoul/template/internal/auth"
	"github.com/thesillyghoul/template/internal/user"
	"github.com/thesillyghoul/template/pkg/token"
)

func (a *App) RegisterRoutes() {
	authRG := a.Router.Group("/auth")
	userRG := a.Router.Group("/users")
	adminRG := a.Router.Group("/admin")

	userRepo := user.NewRepository(a.Database.Client)
	tokenMan := token.NewManager(a.Config.AccessTokenSecret, a.Config.RefreshTokenSecret)

	authService := auth.NewService(userRepo, tokenMan)
	userService := user.NewService(userRepo)
	adminService := admin.NewService(userRepo)

	authHandler := auth.NewHandler(authService, a.Config.GinMode == "release")
	userHandler := user.NewHandler(userService)
	adminHandler := admin.NewHandler(adminService)

	auth.RegisterRoutes(authRG, tokenMan, authHandler)
	user.RegisterRoutes(userRG, tokenMan, userHandler)
	admin.RegisterRoutes(adminRG, tokenMan, adminHandler)
}
