package handler

import (
    "file-storage/internal/api/middleware"
    "file-storage/internal/service"
    "file-storage/pkg/response"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

type FileHandler struct {
    fileSvc service.FileService
}

func NewFileHandler(fileSvc service.FileService) *FileHandler {
    return &FileHandler{fileSvc}
}

func (h *FileHandler) Upload(c *gin.Context) {
    userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

    fileHeader, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, response.Error("file is required"))
        return
    }

    f, err := fileHeader.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, response.Error("failed to open file"))
        return
    }
    defer f.Close()

    version, err := h.fileSvc.Upload(
        userID,
        fileHeader.Filename,
        fileHeader.Header.Get("Content-Type"),
        f,
        fileHeader.Size,
    )
    if err != nil {
        c.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusCreated, response.OK(gin.H{
        "file_id":        version.FileID,
        "version_id":     version.ID,
        "version_number": version.VersionNumber,
        "size_bytes":     version.SizeBytes,
        "checksum":       version.Checksum,
    }))
}

func (h *FileHandler) Download(c *gin.Context) {
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, response.Error("invalid file id"))
        return
    }

    reader, version, err := h.fileSvc.Download(fileID)
    if err != nil {
        c.JSON(http.StatusNotFound, response.Error(err.Error()))
        return
    }

    c.Header("Content-Disposition", "attachment; filename="+version.File.Name)
    c.Header("Content-Type", version.File.MimeType)
    c.DataFromReader(http.StatusOK, version.SizeBytes, version.File.MimeType, reader, nil)
}

func (h *FileHandler) List(c *gin.Context) {
    userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)

    files, err := h.fileSvc.ListFiles(userID, nil)
    if err != nil {
        c.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusOK, response.OK(files))
}

func (h *FileHandler) Delete(c *gin.Context) {
    userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, response.Error("invalid file id"))
        return
    }

    if err := h.fileSvc.DeleteFile(userID, fileID); err != nil {
        c.JSON(http.StatusInternalServerError, response.Error(err.Error()))
        return
    }

    c.JSON(http.StatusOK, response.Message("file deleted"))
}