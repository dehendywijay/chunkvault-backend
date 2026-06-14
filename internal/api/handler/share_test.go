package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"file-storage/internal/api/handler"
	"file-storage/internal/model"
	"file-storage/internal/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func setupShareRouter(shareSvc *mockShareService, userID uuid.UUID) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewShareHandler(shareSvc, validator.NewCustomValidator())

	r.GET("/s/:token", h.Access)

	grp := r.Group("/api/files", injectUser(userID))
	grp.POST("/:id/share", h.Create)
	grp.DELETE("/share/:token", h.Revoke)
	return r
}

// ---- Create ----

func TestShareCreate_Success(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockShareService)
	svc.On("CreateLink", fileID, userID, model.SharePermission("read"), (*string)(nil), (*time.Time)(nil), (*int)(nil)).
		Return(&model.ShareLink{Token: "abc123token"}, nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/"+fileID.String()+"/share",
		jsonBody(t, map[string]any{"permission": "read"}))
	req.Header.Set("Content-Type", "application/json")
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]any)
	assert.Equal(t, "abc123token", data["token"])
	assert.Equal(t, "/s/abc123token", data["share_url"])
	svc.AssertExpectations(t)
}

func TestShareCreate_InvalidFileID(t *testing.T) {
	userID := uuid.New()
	svc := new(mockShareService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/bukan-uuid/share",
		jsonBody(t, map[string]any{"permission": "read"}))
	req.Header.Set("Content-Type", "application/json")
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "CreateLink")
}

func TestShareCreate_InvalidPermission(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockShareService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/"+fileID.String()+"/share",
		jsonBody(t, map[string]any{"permission": "admin"}))
	req.Header.Set("Content-Type", "application/json")
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "CreateLink")
}

func TestShareCreate_MissingPermission(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockShareService)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/"+fileID.String()+"/share",
		jsonBody(t, map[string]any{}))
	req.Header.Set("Content-Type", "application/json")
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "CreateLink")
}

func TestShareCreate_ServiceError(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockShareService)
	svc.On("CreateLink", fileID, userID, model.SharePermission("write"), (*string)(nil), (*time.Time)(nil), (*int)(nil)).
		Return(nil, errors.New("forbidden"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/files/"+fileID.String()+"/share",
		jsonBody(t, map[string]any{"permission": "write"}))
	req.Header.Set("Content-Type", "application/json")
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

// ---- Access ----

func TestShareAccess_Success(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	svc := new(mockShareService)
	svc.On("AccessLink", "validtoken", (*string)(nil)).Return(
		&model.ShareLink{
			FileID:     fileID,
			Token:      "validtoken",
			Permission: model.SharePermissionRead,
			File:       model.File{ID: fileID, Name: "document.pdf"},
		}, nil,
	)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/s/validtoken", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]any)
	assert.Equal(t, "document.pdf", data["file_name"])
	svc.AssertExpectations(t)
}

func TestShareAccess_WithPassword(t *testing.T) {
	userID := uuid.New()
	fileID := uuid.New()
	pw := "secret"
	svc := new(mockShareService)
	svc.On("AccessLink", "protectedtoken", &pw).Return(
		&model.ShareLink{
			FileID:     fileID,
			Token:      "protectedtoken",
			Permission: model.SharePermissionRead,
			File:       model.File{ID: fileID, Name: "private.pdf"},
		}, nil,
	)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/s/protectedtoken?password=secret", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	svc.AssertExpectations(t)
}

func TestShareAccess_Forbidden(t *testing.T) {
	userID := uuid.New()
	svc := new(mockShareService)
	svc.On("AccessLink", "expiredtoken", (*string)(nil)).Return(nil, errors.New("link has expired"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/s/expiredtoken", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	svc.AssertExpectations(t)
}

func TestShareAccess_WrongPassword(t *testing.T) {
	userID := uuid.New()
	pw := "wrongpass"
	svc := new(mockShareService)
	svc.On("AccessLink", "protectedtoken", &pw).Return(nil, errors.New("invalid password"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/s/protectedtoken?password=wrongpass", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	svc.AssertExpectations(t)
}

// ---- Revoke ----

func TestShareRevoke_Success(t *testing.T) {
	userID := uuid.New()
	svc := new(mockShareService)
	svc.On("RevokeLink", "mytoken", userID).Return(nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/share/mytoken", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	svc.AssertExpectations(t)
}

func TestShareRevoke_NotFound(t *testing.T) {
	userID := uuid.New()
	svc := new(mockShareService)
	svc.On("RevokeLink", "unknowntoken", userID).Return(errors.New("link not found"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/share/unknowntoken", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

func TestShareRevoke_Forbidden(t *testing.T) {
	userID := uuid.New()
	svc := new(mockShareService)
	svc.On("RevokeLink", "othertoken", userID).Return(errors.New("forbidden"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/files/share/othertoken", nil)
	setupShareRouter(svc, userID).ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}
