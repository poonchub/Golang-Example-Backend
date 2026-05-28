package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"

    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/dto"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/services"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/utils"
)

// UserHandler handles user-related routes.
type UserHandler struct {
    userService services.UserService
    validate    *validator.Validate
}

// NewUserHandler constructs a new UserHandler.
func NewUserHandler(userService services.UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
        validate:    validator.New(),
    }
}

// GetProfile returns the current user's profile.
// GetProfile godoc 
// @Summary Get current user profile 
// @Description Returns authenticated user profile 
// @Tags users 
// @Security BearerAuth 
// @Produce json 
// @Success 200 {object} dto.UserResponse 
// @Failure 401 {object} map[string]interface{} 
// @Failure 404 {object} map[string]interface{} 
// @Router /users/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
    userID, exists := utils.GetUserIDFromContext(c)
    if !exists {
        utils.JSONError(c, http.StatusUnauthorized, "authorization required", "user id missing from token")
        return
    }

    user, err := h.userService.GetProfile(userID)
    if err != nil {
        utils.JSONError(c, http.StatusNotFound, "profile not found", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusOK, user)
}

// UpdateProfile updates the current user's profile.
// UpdateProfile godoc 
// @Summary Update current user profile 
// @Description Update authenticated user profile information 
// @Tags users 
// @Security BearerAuth 
// @Accept json 
// @Produce json 
// @Param request body dto.UpdateUserRequest true "Update User Payload" 
// @Success 200 {object} dto.UserResponse 
// @Failure 400 {object} map[string]interface{} 
// @Failure 401 {object} map[string]interface{} 
// @Router /users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
    userID, exists := utils.GetUserIDFromContext(c)
    if !exists {
        utils.JSONError(c, http.StatusUnauthorized, "authorization required", "user id missing from token")
        return
    }

    var payload dto.UpdateUserRequest
    if err := c.ShouldBindJSON(&payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "invalid request payload", err.Error())
        return
    }

    if err := h.validate.Struct(payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "validation error", err.Error())
        return
    }

    updatedUser, err := h.userService.UpdateProfile(userID, payload)
    if err != nil {
        utils.JSONError(c, http.StatusBadRequest, "update failed", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusOK, updatedUser)
}

// DeleteUser deletes the current user account.
// DeleteUser godoc 
// @Summary Delete current user 
// @Description Delete authenticated user account 
// @Tags users 
// @Security BearerAuth 
// @Produce json 
// @Success 204 
// @Failure 400 {object} map[string]interface{} 
// @Failure 401 {object} map[string]interface{} 
// @Router /users/profile [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
    userID, exists := utils.GetUserIDFromContext(c)
    if !exists {
        utils.JSONError(c, http.StatusUnauthorized, "authorization required", "user id missing from token")
        return
    }

    if err := h.userService.DeleteUser(userID); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "delete failed", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusNoContent, nil)
}

// GetAllUsers returns a list of all users.
// GetAllUsers godoc 
// @Summary Get all users 
// @Description Returns all registered users 
// @Tags users 
// @Security BearerAuth 
// @Produce json 
// @Success 200 {array} dto.UserResponse 
// @Failure 500 {object} map[string]interface{} 
// @Router /users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
    users, err := h.userService.GetAllUsers()
    if err != nil {
        utils.JSONError(c, http.StatusInternalServerError, "failed to load users", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusOK, users)
}
