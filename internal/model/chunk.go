package model

import (
    "time"
    "github.com/google/uuid"
)

type ChunkStatus string
const (
    ChunkStatusPending    ChunkStatus = "pending"
    ChunkStatusStored     ChunkStatus = "stored"
    ChunkStatusReplicated ChunkStatus = "replicated"
    ChunkStatusFailed     ChunkStatus = "failed"
)

type Chunk struct {
    ID            uuid.UUID   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    VersionID     uuid.UUID   `gorm:"type:uuid;not null;index"`
    ChunkIndex    int         `gorm:"not null"`
    SizeBytes     int         `gorm:"not null"`
    Checksum      string      `gorm:"type:varchar(64);not null"`
    StorageNodeID uuid.UUID   `gorm:"type:uuid;not null"`
    Status        ChunkStatus `gorm:"type:varchar(20);default:'pending'"`
    CreatedAt     time.Time

    // Relations
    Version     FileVersion    `gorm:"foreignKey:VersionID"`
    StorageNode StorageNode    `gorm:"foreignKey:StorageNodeID"`
    Replicas    []ChunkReplica `gorm:"foreignKey:ChunkID"`
}