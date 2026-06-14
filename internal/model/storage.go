package model

import (
    "time"
    "github.com/google/uuid"
)

type StorageNode struct {
    ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Address         string    `gorm:"type:varchar(255);not null"` // host:port
    Region          string    `gorm:"type:varchar(50);not null"`
    CapacityBytes   int64     `gorm:"not null"`
    UsedBytes       int64     `gorm:"default:0"`
    IsHealthy       bool      `gorm:"default:true"`
    LastHeartbeatAt *time.Time
    CreatedAt       time.Time

    // Relations
    Chunks   []Chunk        `gorm:"foreignKey:StorageNodeID"`
    Replicas []ChunkReplica `gorm:"foreignKey:StorageNodeID"`
}

// UsedPercent helper untuk storage balancing
func (n *StorageNode) UsedPercent() float64 {
    if n.CapacityBytes == 0 {
        return 0
    }
    return float64(n.UsedBytes) / float64(n.CapacityBytes) * 100
}