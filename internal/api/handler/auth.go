package handler

import (
	"file-storage/internal/dto"
	"file-storage/internal/service"
    "file-storage/internal/validator"
	"file-storage/pkg/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
    authSvc service.AuthService
    validator validator.CustomValidator
}

func NewAuthHandler(authSvc service.AuthService, validator validator.CustomValidator) *AuthHandler {
    return &AuthHandler{
        authSvc,
        validator,
    }
}

func (h *AuthHandler) Register(c *gin.Context) {
    var req *dto.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := h.validator.Validate(req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    user, err := h.authSvc.Register(req.Email, req.Password, req.DisplayName)
    if err != nil {
        c.JSON(http.StatusConflict, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusCreated, response.OK(gin.H{
        "id":           user.ID,
        "email":        user.Email,
        "display_name": user.DisplayName,
    }))
}

func (h *AuthHandler) Login(c *gin.Context) {
    var req *dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := h.validator.Validate(req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    token, err := h.authSvc.Login(req.Email, req.Password)
    if err != nil {
        c.JSON(http.StatusUnauthorized, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusOK, response.OK(gin.H{"token": token}))
}