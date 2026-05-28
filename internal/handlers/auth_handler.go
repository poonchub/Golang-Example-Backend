package handlers

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/go-playground/validator/v10"

    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/dto"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/services"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/utils"
)

// AuthHandler handles authentication routes.
type AuthHandler struct {
    authService services.AuthService
    validate    *validator.Validate
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService services.AuthService) *AuthHandler {
    return &AuthHandler{
        authService: authService,
        validate:    validator.New(),
    }
}

// Register creates a new user account.
// Register godoc 
// @Summary Register new user 
// @Description Create a new user account 
// @Tags auth 
// @Accept json 
// @Produce json 
// @Param request body dto.RegisterRequest true "Register Payload" 
// @Success 201 {object} dto.AuthResponse 
// @Failure 400 {object} map[string]interface{} 
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
    var payload dto.RegisterRequest
    if err := c.ShouldBindJSON(&payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "invalid request payload", err.Error())
        return
    }

    if err := h.validate.Struct(payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "validation error", err.Error())
        return
    }

    authResponse, err := h.authService.Register(payload)
    if err != nil {
        utils.JSONError(c, http.StatusBadRequest, "registration failed", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusCreated, authResponse)
}

// Login authenticates a user and returns a JWT token.
// Login godoc 
// @Summary Login user 
// @Description Authenticate user and return JWT token 
// @Tags auth 
// @Accept json 
// @Produce json 
// @Param request body dto.LoginRequest true "Login Payload" 
// @Success 200 {object} dto.AuthResponse 
// @Failure 400 {object} map[string]interface{} 
// @Failure 401 {object} map[string]interface{} 
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
    var payload dto.LoginRequest
    if err := c.ShouldBindJSON(&payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "invalid request payload", err.Error())
        return
    }

    if err := h.validate.Struct(payload); err != nil {
        utils.JSONError(c, http.StatusBadRequest, "validation error", err.Error())
        return
    }

    authResponse, err := h.authService.Login(payload)
    if err != nil {
        utils.JSONError(c, http.StatusUnauthorized, "login failed", err.Error())
        return
    }

    utils.JSONSuccess(c, http.StatusOK, authResponse)
}
