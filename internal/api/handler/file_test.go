package handler_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"file-storage/internal/api/handler"
	"file-storage/internal/api/middleware"
	"file-storage/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"bytes"
)

func injectUser(userID uuid.UUID) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(middleware.UserIDKey, userID)
		c.Next()
	}
}

func setupFileRouter(svc *mockFileService, userID uuid.UUID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewFileHandler(svc)
	grp := r.Group("/api/files", injectUser(userID))
	grp.POST("/upload", h.Upload)
	grp.GET("", h.List)
	grp.GET("/:id/download", h.Download)
	grp.DELETE("/:id", h.Delete)
	return r
}

func multipartFile(t *testing.T, filename, content string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(fw, content)
	w.Close()
	return &buf, w.FormDataContentType()
}

// ---- Upload ----

func TestUpload_Success(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	versionID := uuid.New()

	svc := new(mockFileService)
	svc.On("Upload", userID, "test.txt", mock.AnythingOfType("string"), mock.Anything, mock.AnythingOfType("int64")).
		Return(&model.FileVersion{
			ID: versionID, FileID: fileID, VersionNumber: 1, SizeBytes: 12, Checksum: "abc123",
		}, nil)

	body, ct := multipartFile(t, "test.txt", "hello world!")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/upload", body)
	req.Header.Set("Content-Type", ct)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.True(t, resp["success"].(bool))
	svc.AssertExpectations(t)
}

func TestUpload_NoFilePart(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/upload", strings.NewReader(""))
	req.Header.Set("Content-Type", "multipart/form-data; boundary=xxx")
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Upload")
}

func TestUpload_ServiceError(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)
	svc.On("Upload", userID, "test.txt", mock.Anything, mock.Anything, mock.Anything).
		Return(nil, errors.New("storage quota exceeded"))

	body, ct := multipartFile(t, "test.txt", "data")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/upload", body)
	req.Header.Set("Content-Type", ct)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

// ---- List ----

func TestList_Success(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)
	svc.On("ListFiles", userID, (*uuid.UUID)(nil)).Return([]model.File{
		{ID: uuid.New(), Name: "report.pdf", UserID: userID},
		{ID: uuid.New(), Name: "photo.png", UserID: userID},
	}, nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/files", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].([]any)
	assert.Len(t, data, 2)
	svc.AssertExpectations(t)
}

func TestList_ServiceError(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)
	svc.On("ListFiles", userID, (*uuid.UUID)(nil)).Return(nil, errors.New("db error"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/files", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

// ---- Download ----

func TestDownload_Success(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockFileService)

	version := &model.FileVersion{
		ID:        uuid.New(),
		FileID:    fileID,
		SizeBytes: 5,
		File:      model.File{Name: "doc.pdf", MimeType: "application/pdf"},
	}
	svc.On("Download", fileID).Return(io.NopCloser(strings.NewReader("hello")), version, nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/files/"+fileID.String()+"/download", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/pdf", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Header().Get("Content-Disposition"), "doc.pdf")
	svc.AssertExpectations(t)
}

func TestDownload_InvalidID(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/files/bukan-uuid/download", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Download")
}

func TestDownload_NotFound(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockFileService)
	svc.On("Download", fileID).Return(nil, nil, errors.New("record not found"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/files/"+fileID.String()+"/download", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	svc.AssertExpectations(t)
}

// ---- Delete ----

func TestDelete_Success(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockFileService)
	svc.On("DeleteFile", userID, fileID).Return(nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/"+fileID.String(), nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	svc.AssertExpectations(t)
}

func TestDelete_InvalidID(t *testing.T) {
	userID := uuid.New()
	svc := new(mockFileService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/bukan-uuid", nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "DeleteFile")
}

func TestDelete_Forbidden(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockFileService)
	svc.On("DeleteFile", userID, fileID).Return(errors.New("forbidden"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/"+fileID.String(), nil)
	setupFileRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}
