package model

import (
    "time"
    "github.com/google/uuid"
)

type FileVersion struct {
    ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    FileID        uuid.UUID `gorm:"type:uuid;not null;index"`
    VersionNumber int       `gorm:"not null"`
    SizeBytes     int64     `gorm:"not null"`
    Checksum      string    `gorm:"type:varchar(64);not null"` // SHA-256
    UploadedBy    uuid.UUID `gorm:"type:uuid;not null"`
    CreatedAt     time.Time

    // Relations
    File   File    `gorm:"foreignKey:FileID"`
    Uploader User  `gorm:"foreignKey:UploadedBy"`
    Chunks []Chunk `gorm:"foreignKey:VersionID"`
}