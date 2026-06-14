package handler

import (
	"file-storage/internal/api/middleware"
	"file-storage/internal/dto"
	"file-storage/internal/model"
	"file-storage/internal/service"
	"file-storage/internal/validator"
	"file-storage/pkg/response"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ShareHandler struct {
    shareSvc service.ShareService
    validator validator.CustomValidator
}

func NewShareHandler(shareSvc service.ShareService, validator validator.CustomValidator) *ShareHandler {
    return &ShareHandler{
        shareSvc,
        validator,
    }
}

func (h *ShareHandler) Create(c *gin.Context) {
    userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, response.Error("invalid file id"))
        return
    }

    var req *dto.CreateShareRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    if err := h.validator.Validate(req); err != nil {
        c.JSON(http.StatusBadRequest, response.Error(err.Error()))
        return
    }

    var expiresAt *time.Time
    if req.ExpiresInSec != nil {
        t := time.Now().Add(time.Duration(*req.ExpiresInSec) * time.Second)
        expiresAt = &t
    }

    link, err := h.shareSvc.CreateLink(
        fileID, userID,
        model.SharePermission(req.Permission),
        req.Password,
        expiresAt,
        req.MaxDownloads,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusCreated, response.OK(gin.H{
        "token":      link.Token,
        "share_url":  "/s/" + link.Token,
        "expires_at": link.ExpiresAt,
    }))
}

func (h *ShareHandler) Access(c *gin.Context) {
    token := c.Param("token")
    var password *string
    if p := c.Query("password"); p != "" {
        password = &p
    }

    link, err := h.shareSvc.AccessLink(token, password)
    if err != nil {
        c.JSON(http.StatusForbidden, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusOK, response.OK(gin.H{
        "file_id":   link.FileID,
        "file_name": link.File.Name,
        "permission": link.Permission,
    }))
}

func (h *ShareHandler) Revoke(c *gin.Context) {
    userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
    token := c.Param("token")

    if err := h.shareSvc.RevokeLink(token, userID); err != nil {
        c.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusOK, response.Message("share link revoked"))
}