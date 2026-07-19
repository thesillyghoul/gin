package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/thesillyghoul/template/internal/user"
)

type Handler struct {
	service Service
	secure  bool
}

func NewHandler(service Service, secure bool) *Handler {
	return &Handler{
		service: service,
		secure:  secure,
	}
}

type CookieConfig struct {
	Path     string
	MaxAge   int
	HttpOnly bool
	Secure   bool
	SameSite http.SameSite
}

func (h *Handler) cookieConfig() CookieConfig {
	return CookieConfig{
		Path:     "/",
		MaxAge:   24 * 60 * 60,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteStrictMode,
	}
}

func (h *Handler) Register(c *gin.Context) {
	var input user.RegisterDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err := h.service.Register(input); err != nil {
		switch err {
		case ErrEmailExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Email already exists"})
		case ErrUsernameExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Username already taken"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		}
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

func (h *Handler) Login(c *gin.Context) {
	var input user.LoginDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	accessToken, refreshToken, err := h.service.Login(input)
	if err != nil {
		if err == ErrInvalidCredentials {
			c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	opts := h.cookieConfig()

	c.SetSameSite(opts.SameSite)
	c.SetCookie("refreshToken", refreshToken, opts.MaxAge, opts.Path, "", opts.Secure, opts.HttpOnly)

	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken})
}

func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refreshToken")
	if err != nil || refreshToken == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Refresh token required"})
		return
	}

	accessToken, newRefreshToken, err := h.service.Refresh(refreshToken)
	if err != nil {
		switch err {
		case ErrInvalidRefreshToken, ErrRevokedRefreshToken:
			c.JSON(http.StatusForbidden, gin.H{"message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		}
		return
	}

	opts := h.cookieConfig()

	c.SetSameSite(opts.SameSite)
	c.SetCookie("refreshToken", newRefreshToken, opts.MaxAge, opts.Path, "", opts.Secure, opts.HttpOnly)

	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken})
}

func (h *Handler) Logout(c *gin.Context) {
	idValue, exists := c.Get("id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	idString, ok := idValue.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid authentication context"})
		return
	}

	userID, err := uuid.Parse(idString)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Invalid user id"})
		return
	}

	if err := h.service.Logout(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	opts := h.cookieConfig()

	c.SetCookie("refreshToken", "", -1, "/", "", opts.Secure, opts.HttpOnly)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}
