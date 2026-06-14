package main

import (
	"file-storage/internal/api"
	"file-storage/internal/api/handler"
	"file-storage/internal/config"
	"file-storage/internal/database"
	"file-storage/internal/repository"
	"file-storage/internal/service"
	"file-storage/internal/validator"
	jwtpkg "file-storage/pkg/jwt"
	"file-storage/pkg/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type App struct {
	cfg    *config.Config
	db     *gorm.DB
	router *gin.Engine
}

func NewApp(cfg *config.Config) (*App, error) {
	// Database
	db, err := database.NewPostgres(cfg.DB.DSN)
	if err != nil {
		return nil, err
	}

	if err := database.AutoMigrate(db); err != nil {
		return nil, err
	}

	validator := validator.NewCustomValidator()

	// MinIO
	minioStore, err := storage.NewMinioStore(
		cfg.Minio.Endpoint,
		cfg.Minio.AccessKey,
		cfg.Minio.SecretKey,
		cfg.Minio.Bucket,
		cfg.Minio.UseSSL,
	)
	if err != nil {
		return nil, err
	}
	if err := minioStore.EnsureBucket(); err != nil {
		return nil, err
	}

	// Repositories
	userRepo    := repository.NewUserRepository(db)
	fileRepo    := repository.NewFileRepository(db)
	versionRepo := repository.NewVersionRepository(db)
	chunkRepo   := repository.NewChunkRepository(db)
	nodeRepo    := repository.NewNodeRepository(db)
	shareRepo   := repository.NewShareRepository(db)

	// JWT
	jwtSvc := jwtpkg.New(cfg.JWT.Secret, cfg.JWT.ExpireHour)

	// Services
	authSvc  := service.NewAuthService(userRepo, jwtSvc)
	fileSvc  := service.NewFileService(fileRepo, versionRepo, chunkRepo, nodeRepo, userRepo, minioStore, cfg.Storage.ChunkSizeBytes)
	shareSvc := service.NewShareService(shareRepo, fileRepo)

	// Handlers
	authHandler  := handler.NewAuthHandler(authSvc, validator)
	fileHandler  := handler.NewFileHandler(fileSvc)
	shareHandler := handler.NewShareHandler(shareSvc, validator)

	// Router
	router := api.NewRouter(jwtSvc, authHandler, fileHandler, shareHandler)

	return &App{
		cfg:    cfg,
		db:     db,
		router: router,
	}, nil
}

func (a *App) Run() error {
	return a.router.Run(":" + a.cfg.App.Port)
}