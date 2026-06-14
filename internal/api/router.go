package api

import (
    "file-storage/internal/api/handler"
    "file-storage/internal/api/middleware"
    jwtpkg "file-storage/pkg/jwt"
    "github.com/gin-gonic/gin"
)

func NewRouter(
    jwtSvc *jwtpkg.JWTService,
    authHandler *handler.AuthHandler,
    fileHandler *handler.FileHandler,
    shareHandler *handler.ShareHandler,
) *gin.Engine {
    r := gin.Default()

    // Public routes
    auth := r.Group("/auth")
    {
        auth.POST("/register", authHandler.Register)
        auth.POST("/login", authHandler.Login)
    }

    // Share access (public)
    r.GET("/s/:token", shareHandler.Access)

    // Protected routes
    api := r.Group("/api", middleware.Auth(jwtSvc))
    {
        files := api.Group("/files")
        {
            files.POST("/upload", fileHandler.Upload)
            files.GET("", fileHandler.List)
            files.GET("/:id/download", fileHandler.Download)
            files.DELETE("/:id", fileHandler.Delete)
            files.POST("/:id/share", shareHandler.Create)
            files.DELETE("/share/:token", shareHandler.Revoke)
        }
    }

    return r
}