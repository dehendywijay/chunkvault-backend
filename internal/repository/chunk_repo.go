package repository

import (
    "file-storage/internal/model"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type ChunkRepository interface {
    CreateBatch(chunks []model.Chunk) error
    FindByVersionID(versionID uuid.UUID) ([]model.Chunk, error)
    UpdateStatus(id uuid.UUID, status model.ChunkStatus) error
    CreateReplica(replica *model.ChunkReplica) error
    FindReplicasByChunkID(chunkID uuid.UUID) ([]model.ChunkReplica, error)
    UpdateReplicaStatus(id uuid.UUID, status model.ReplicaStatus) error
}

type chunkRepository struct {
    db *gorm.DB
}

func NewChunkRepository(db *gorm.DB) ChunkRepository {
    return &chunkRepository{db}
}

func (r *chunkRepository) CreateBatch(chunks []model.Chunk) error {
    return r.db.CreateInBatches(chunks, 100).Error
}

func (r *chunkRepository) FindByVersionID(versionID uuid.UUID) ([]model.Chunk, error) {
    var chunks []model.Chunk
    err := r.db.Where("version_id = ?", versionID).
        Order("chunk_index ASC").
        Find(&chunks).Error
    return chunks, err
}

func (r *chunkRepository) UpdateStatus(id uuid.UUID, status model.ChunkStatus) error {
    return r.db.Model(&model.Chunk{}).
        Where("id = ?", id).
        Update("status", status).Error
}

func (r *chunkRepository) CreateReplica(replica *model.ChunkReplica) error {
    return r.db.Create(replica).Error
}

func (r *chunkRepository) FindReplicasByChunkID(chunkID uuid.UUID) ([]model.ChunkReplica, error) {
    var replicas []model.ChunkReplica
    err := r.db.Where("chunk_id = ?", chunkID).Find(&replicas).Error
    return replicas, err
}

func (r *chunkRepository) UpdateReplicaStatus(id uuid.UUID, status model.ReplicaStatus) error {
    return r.db.Model(&model.ChunkReplica{}).
        Where("id = ?", id).
        Update("status", status).Error
}