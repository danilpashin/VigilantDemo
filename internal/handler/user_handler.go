package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"vigilant/internal/auth"
	"vigilant/internal/domain"
	"vigilant/internal/models"
	"vigilant/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct{ users service.UserService }

func NewUserHandler(users service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) AuthorizeUser(c *gin.Context) {
	var request domain.AuthorizeUserDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "login and password are required")
		return
	}

	token, err := h.users.AuthorizeUser(c.Request.Context(), request.Login, request.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		respondWithError(c, http.StatusUnauthorized, "invalid login or password")
		return
	}
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not authorize user")
		return
	}
	userID, err := auth.ValidateToken(token)
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not resolve authorized user")
		return
	}
	c.Set("userID", userID)
	c.JSON(http.StatusOK, gin.H{"token": token, "token_type": "Bearer"})
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var request domain.UserDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(request.Password) > 72 {
		respondWithError(c, http.StatusBadRequest, "password must be at most 72 bytes")
		return
	}

	user := &models.User{
		Name:   request.Name,
		Login:  request.Login,
		RoleID: request.RoleID,
	}
	if err := h.users.CreateUser(c.Request.Context(), user, request.Password); err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not create user")
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.users.ListUsers(c.Request.Context())
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not list users")
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		respondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	user, err := h.users.GetUser(c.Request.Context(), id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondWithError(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not get user")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		respondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	var request domain.UserDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}
	if len(request.Password) > 72 {
		respondWithError(c, http.StatusBadRequest, "password must be at most 72 bytes")
		return
	}

	user := &models.User{
		Name:   request.Name,
		Login:  request.Login,
		RoleID: request.RoleID,
	}
	if err := h.users.UpdateUser(c.Request.Context(), id, user, request.Password); errors.Is(err, gorm.ErrRecordNotFound) {
		respondWithError(c, http.StatusNotFound, "user not found")
		return
	} else if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not update user")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "authenticated user is unavailable")
		return
	}
	user, err := h.users.GetUser(c.Request.Context(), userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondWithError(c, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not load profile")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "authenticated user is unavailable")
		return
	}
	var request domain.ProfileUpdateDTO
	if err := c.ShouldBindJSON(&request); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid profile fields or new password must be 8-72 characters")
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	request.Login = strings.TrimSpace(request.Login)
	if len(request.NewPassword) > 72 {
		respondWithError(c, http.StatusBadRequest, "new password must be at most 72 bytes")
		return
	}
	if len(request.Name) < 2 || request.Login == "" {
		respondWithError(c, http.StatusBadRequest, "name and login are required")
		return
	}

	profile := &models.User{Name: request.Name, Login: request.Login}
	err := h.users.UpdateOwnProfile(c.Request.Context(), userID, profile, request.CurrentPassword, request.NewPassword)
	switch {
	case errors.Is(err, service.ErrInvalidCurrentPassword):
		respondWithError(c, http.StatusBadRequest, "current password is incorrect")
	case errors.Is(err, service.ErrLoginAlreadyExists):
		respondWithError(c, http.StatusConflict, "login is already in use")
	case errors.Is(err, gorm.ErrRecordNotFound):
		respondWithError(c, http.StatusNotFound, "user not found")
	case err != nil:
		respondWithError(c, http.StatusInternalServerError, "could not update profile")
	default:
		c.Status(http.StatusNoContent)
	}
}

func currentUserID(c *gin.Context) (int, bool) {
	value, exists := c.Get("userID")
	userID, ok := value.(int)
	return userID, exists && ok && userID > 0
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		respondWithError(c, http.StatusBadRequest, "invalid user id")
		return
	}

	if err := h.users.DeleteUser(c.Request.Context(), id); errors.Is(err, gorm.ErrRecordNotFound) {
		respondWithError(c, http.StatusNotFound, "user not found")
		return
	} else if err != nil {
		respondWithError(c, http.StatusInternalServerError, "could not delete user")
		return
	}
	c.Status(http.StatusNoContent)
}
