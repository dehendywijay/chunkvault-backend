package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type VersionRepository interface {
    Create(v *model.FileVersion) error
    FindByFileID(fileID uuid.UUID) ([]model.FileVersion, error)
    FindByFileIDAndVersion(fileID uuid.UUID, versionNumber int) (*model.FileVersion, error)
    LatestVersion(fileID uuid.UUID) (*model.FileVersion, error)
}

type versionRepository struct {
    db *gorm.DB
}

func NewVersionRepository(db *gorm.DB) VersionRepository {
    return &versionRepository{db}
}

func (r *versionRepository) Create(v *model.FileVersion) error {
    return r.db.Create(v).Error
}

func (r *versionRepository) FindByFileID(fileID uuid.UUID) ([]model.FileVersion, error) {
    var versions []model.FileVersion
    err := r.db.Where("file_id = ?", fileID).
        Order("version_number DESC").
        Find(&versions).Error
    return versions, err
}

func (r *versionRepository) FindByFileIDAndVersion(fileID uuid.UUID, versionNumber int) (*model.FileVersion, error) {
    var v model.FileVersion
    err := r.db.Preload("Chunks").
        First(&v, "file_id = ? AND version_number = ?", fileID, versionNumber).Error
    return &v, err
}

func (r *versionRepository) LatestVersion(fileID uuid.UUID) (*model.FileVersion, error) {
    var v model.FileVersion
    err := r.db.Where("file_id = ?", fileID).
        Order("version_number DESC").
        First(&v).Error
    return &v, err
}