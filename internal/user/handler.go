package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetProfile(c *gin.Context) {
	username := c.Param("username")
	if username == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Username parameter is required"})
		return
	}

	requesterID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	role, exists := c.Get("role")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	profile, err := h.service.GetProfile(username, requesterID, role.(string))
	if err != nil {
		switch err {
		case ErrUserNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	var input UpdateProfileDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	updatedUser, err := h.service.UpdateProfile(userID, input)
	if err != nil {
		switch err {
		case ErrNoUpdateFields:
			c.JSON(http.StatusBadRequest, gin.H{"message": "No valid fields provided for update"})
		case ErrEmailExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Email already exists"})
		case ErrUsernameExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Username already taken"})
		case ErrUserNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, updatedUser)
}

func (h *Handler) DeleteProfile(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	if err = h.service.DeleteProfile(userID); err != nil {
		if err == ErrUserNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Your account has been successfully deleted"})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication required"})
		return
	}

	var input ChangePasswordDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if err = h.service.ChangePassword(userID, input); err != nil {
		switch err {
		case ErrIncorrectCurrentPassword:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Incorrect current password"})
		case ErrUserNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Password updated successfully"})
}

func getUserIDFromContext(c *gin.Context) (uuid.UUID, error) {
	idValue, exists := c.Get("id")
	if !exists {
		return uuid.Nil, ErrAuthenticationRequired
	}

	idString, ok := idValue.(string)
	if !ok {
		return uuid.Nil, ErrAuthenticationRequired
	}
	return uuid.Parse(idString)
}
