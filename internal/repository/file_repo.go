package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type FileRepository interface {
    Create(file *model.File) error
    FindByID(id uuid.UUID) (*model.File, error)
    FindByUserID(userID uuid.UUID, parentID *uuid.UUID) ([]model.File, error)
    SoftDelete(id uuid.UUID) error
    UpdateSize(id uuid.UUID, sizeBytes int64) error
}

type fileRepository struct {
    db *gorm.DB
}

func NewFileRepository(db *gorm.DB) FileRepository {
    return &fileRepository{db}
}

func (r *fileRepository) Create(file *model.File) error {
    return r.db.Create(file).Error
}

func (r *fileRepository) FindByID(id uuid.UUID) (*model.File, error) {
    var file model.File
    err := r.db.Preload("Versions").First(&file, "id = ?", id).Error
    return &file, err
}

func (r *fileRepository) FindByUserID(userID uuid.UUID, parentID *uuid.UUID) ([]model.File, error) {
    var files []model.File
    q := r.db.Where("user_id = ?", userID)
    if parentID == nil {
        q = q.Where("parent_folder_id IS NULL")
    } else {
        q = q.Where("parent_folder_id = ?", parentID)
    }
    err := q.Find(&files).Error
    return files, err
}

func (r *fileRepository) SoftDelete(id uuid.UUID) error {
    return r.db.Delete(&model.File{}, "id = ?", id).Error
}

func (r *fileRepository) UpdateSize(id uuid.UUID, sizeBytes int64) error {
    return r.db.Model(&model.File{}).
        Where("id = ?", id).
        Update("size_bytes", sizeBytes).
        Error
}