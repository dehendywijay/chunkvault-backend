package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type UserRepository interface {
    Create(user *model.User) error
    FindByID(id uuid.UUID) (*model.User, error)
    FindByEmail(email string) (*model.User, error)
    UpdateStorageUsed(id uuid.UUID, delta int64) error
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{db}
}

func (r *userRepository) Create(user *model.User) error {
    return r.db.Create(user).Error
}

func (r *userRepository) FindByID(id uuid.UUID) (*model.User, error) {
    var user model.User
    err := r.db.First(&user, "id = ?", id).Error
    return &user, err
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
    var user model.User
    err := r.db.First(&user, "email = ?", email).Error
    return &user, err
}

func (r *userRepository) UpdateStorageUsed(id uuid.UUID, delta int64) error {
    return r.db.Model(&model.User{}).
        Where("id = ?", id).
        Update("storage_used_bytes", gorm.Expr("storage_used_bytes + ?", delta)).
        Error
}