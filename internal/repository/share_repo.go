package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type ShareRepository interface {
    Create(link *model.ShareLink) error
    FindByToken(token string) (*model.ShareLink, error)
    FindByFileID(fileID uuid.UUID) ([]model.ShareLink, error)
    IncrementDownload(id uuid.UUID) error
    Delete(id uuid.UUID) error
}

type shareRepository struct {
    db *gorm.DB
}

func NewShareRepository(db *gorm.DB) ShareRepository {
    return &shareRepository{db}
}

func (r *shareRepository) Create(link *model.ShareLink) error {
    return r.db.Create(link).Error
}

func (r *shareRepository) FindByToken(token string) (*model.ShareLink, error) {
    var link model.ShareLink
    err := r.db.Preload("File").First(&link, "token = ?", token).Error
    return &link, err
}

func (r *shareRepository) FindByFileID(fileID uuid.UUID) ([]model.ShareLink, error) {
    var links []model.ShareLink
    err := r.db.Where("file_id = ?", fileID).Find(&links).Error
    return links, err
}

func (r *shareRepository) IncrementDownload(id uuid.UUID) error {
    return r.db.Model(&model.ShareLink{}).
        Where("id = ?", id).
        Update("download_count", gorm.Expr("download_count + 1")).Error
}

func (r *shareRepository) Delete(id uuid.UUID) error {
    return r.db.Delete(&model.ShareLink{}, "id = ?", id).Error
}