package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
    "time"
)

type NodeRepository interface {
    Create(node *model.StorageNode) error
    FindAll() ([]model.StorageNode, error)
    FindHealthy() ([]model.StorageNode, error)
    FindByID(id uuid.UUID) (*model.StorageNode, error)
    UpdateUsed(id uuid.UUID, delta int64) error
    UpdateHealth(id uuid.UUID, healthy bool) error
    UpdateHeartbeat(id uuid.UUID) error
}

type nodeRepository struct {
    db *gorm.DB
}

func NewNodeRepository(db *gorm.DB) NodeRepository {
    return &nodeRepository{db}
}

func (r *nodeRepository) Create(node *model.StorageNode) error {
    return r.db.Create(node).Error
}

func (r *nodeRepository) FindAll() ([]model.StorageNode, error) {
    var nodes []model.StorageNode
    err := r.db.Find(&nodes).Error
    return nodes, err
}

func (r *nodeRepository) FindHealthy() ([]model.StorageNode, error) {
    var nodes []model.StorageNode
    err := r.db.Where("is_healthy = true").Find(&nodes).Error
    return nodes, err
}

func (r *nodeRepository) FindByID(id uuid.UUID) (*model.StorageNode, error) {
    var node model.StorageNode
    err := r.db.First(&node, "id = ?", id).Error
    return &node, err
}

func (r *nodeRepository) UpdateUsed(id uuid.UUID, delta int64) error {
    return r.db.Model(&model.StorageNode{}).
        Where("id = ?", id).
        Update("used_bytes", gorm.Expr("used_bytes + ?", delta)).Error
}

func (r *nodeRepository) UpdateHealth(id uuid.UUID, healthy bool) error {
    return r.db.Model(&model.StorageNode{}).
        Where("id = ?", id).
        Update("is_healthy", healthy).Error
}

func (r *nodeRepository) UpdateHeartbeat(id uuid.UUID) error {
    now := time.Now()
    return r.db.Model(&model.StorageNode{}).
        Where("id = ?", id).
        Update("last_heartbeat_at", now).Error
}