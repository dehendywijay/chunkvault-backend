package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"file-storage/internal/api/handler"
	"file-storage/internal/model"
	"file-storage/internal/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func setupAuthRouter(svc *mockAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewAuthHandler(svc, validator.NewCustomValidator())
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	return r
}

func jsonBody(t *testing.T, v any) *bytes.Reader {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(b)
}

func TestRegister_Success(t *testing.T) {
	svc := new(mockAuthService)
	userID := uuid.New()
	svc.On("Register", "user@example.com", "password123", "Budi").Return(
		&model.User{ID: userID, Email: "user@example.com", DisplayName: "Budi"}, nil,
	)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", jsonBody(t, map[string]string{
		"email": "user@example.com", "password": "password123", "display_name": "Budi",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	assert.True(t, resp["success"].(bool))
	data := resp["data"].(map[string]any)
	assert.Equal(t, "user@example.com", data["email"])
	svc.AssertExpectations(t)
}

func TestRegister_InvalidEmail(t *testing.T) {
	svc := new(mockAuthService)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", jsonBody(t, map[string]string{
		"email": "bukan-email", "password": "password123",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Register")
}

func TestRegister_PasswordTooShort(t *testing.T) {
	svc := new(mockAuthService)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", jsonBody(t, map[string]string{
		"email": "user@example.com", "password": "short",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Register")
}

func TestRegister_EmailConflict(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Register", "dupe@example.com", "password123", "").Return(
		nil, errors.New("email already registered"),
	)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/register", jsonBody(t, map[string]string{
		"email": "dupe@example.com", "password": "password123",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
	svc.AssertExpectations(t)
}

func TestLogin_Success(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Login", "user@example.com", "password123").Return("jwt.token.here", nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", jsonBody(t, map[string]string{
		"email": "user@example.com", "password": "password123",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]any)
	assert.Equal(t, "jwt.token.here", data["token"])
	svc.AssertExpectations(t)
}

func TestLogin_MissingFields(t *testing.T) {
	svc := new(mockAuthService)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", jsonBody(t, map[string]string{
		"email": "user@example.com",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Login")
}

func TestLogin_InvalidCredentials(t *testing.T) {
	svc := new(mockAuthService)
	svc.On("Login", "user@example.com", "wrongpass").Return("", errors.New("invalid email or password"))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/login", jsonBody(t, map[string]string{
		"email": "user@example.com", "password": "wrongpass",
	}))
	req.Header.Set("Content-Type", "application/json")
	setupAuthRouter(svc).ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	svc.AssertExpectations(t)
}
