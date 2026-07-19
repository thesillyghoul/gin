package app

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/thesillyghoul/template/internal/config"
	"github.com/thesillyghoul/template/internal/database"
	"github.com/thesillyghoul/template/internal/router"
)

type App struct {
	Config   *config.Config
	Router   *gin.Engine
	Server   *http.Server
	Database *database.Database
}

func New() (*App, error) {
	c, err := config.Load()
	if err != nil {
		return nil, err
	}

	d, err := database.Open(c.PostgresUri)
	if err != nil {
		return nil, err
	}

	r := router.New()
	s := &http.Server{
		Addr:         ":" + c.Port,
		Handler:      r,
		IdleTimeout:  60 * time.Second,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
	}

	return &App{
		Config:   c,
		Router:   r,
		Server:   s,
		Database: d,
	}, nil
}
