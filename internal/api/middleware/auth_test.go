package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"file-storage/internal/api/middleware"
	jwtpkg "file-storage/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const testSecret = "test-secret-key"

func setupMiddlewareRouter() (*gin.Engine, *jwtpkg.JWTService) {
	gin.SetMode(gin.TestMode)
	jwtSvc := jwtpkg.New(testSecret, 1)
	r := gin.New()
	r.GET("/protected", middleware.Auth(jwtSvc), func(c *gin.Context) {
		userID := c.MustGet(middleware.UserIDKey).(uuid.UUID)
		c.JSON(http.StatusOK, gin.H{"user_id": userID})
	})
	return r, jwtSvc
}

func TestAuth_ValidToken(t *testing.T) {
	r, jwtSvc := setupMiddlewareRouter()
	userID := uuid.New()
	token, err := jwtSvc.Generate(userID, "user@example.com")
	assert.NoError(t, err)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuth_MissingHeader(t *testing.T) {
	r, _ := setupMiddlewareRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_WrongPrefix(t *testing.T) {
	r, jwtSvc := setupMiddlewareRouter()
	userID := uuid.New()
	token, _ := jwtSvc.Generate(userID, "user@example.com")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Token "+token) // bukan "Bearer"
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_InvalidToken(t *testing.T) {
	r, _ := setupMiddlewareRouter()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer this.is.not.valid")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_WrongSecret(t *testing.T) {
	r, _ := setupMiddlewareRouter()
	// Token dibuat dengan secret berbeda
	otherJWT := jwtpkg.New("different-secret", 1)
	token, _ := otherJWT.Generate(uuid.New(), "x@x.com")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_SetsUserIDInContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtSvc := jwtpkg.New(testSecret, 1)
	userID := uuid.New()

	var capturedID uuid.UUID
	r := gin.New()
	r.GET("/check", middleware.Auth(jwtSvc), func(c *gin.Context) {
		capturedID = c.MustGet(middleware.UserIDKey).(uuid.UUID)
		c.Status(http.StatusOK)
	})

	token, _ := jwtSvc.Generate(userID, "user@example.com")
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, userID, capturedID)
}
