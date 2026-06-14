package model

import (
    "time"
    "github.com/google/uuid"
)

type ReplicaStatus string
const (
    ReplicaStatusPending ReplicaStatus = "pending"
    ReplicaStatusSynced  ReplicaStatus = "synced"
    ReplicaStatusFailed  ReplicaStatus = "failed"
)

type ChunkReplica struct {
    ID            uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    ChunkID       uuid.UUID     `gorm:"type:uuid;not null;index"`
    StorageNodeID uuid.UUID     `gorm:"type:uuid;not null;index"`
    Status        ReplicaStatus `gorm:"type:varchar(20);default:'pending'"`
    SyncedAt      *time.Time

    // Relations
    Chunk       Chunk       `gorm:"foreignKey:ChunkID"`
    StorageNode StorageNode `gorm:"foreignKey:StorageNodeID"`
}