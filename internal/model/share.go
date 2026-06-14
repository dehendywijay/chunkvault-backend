package model

import (
    "time"
    "github.com/google/uuid"
)

type SharePermission string
const (
    SharePermissionRead  SharePermission = "read"
    SharePermissionWrite SharePermission = "write"
)

type ShareLink struct {
    ID            uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    FileID        uuid.UUID       `gorm:"type:uuid;not null;index"`
    Token         string          `gorm:"type:varchar(64);uniqueIndex;not null"`
    CreatedBy     uuid.UUID       `gorm:"type:uuid;not null"`
    Permission    SharePermission `gorm:"type:varchar(10);default:'read'"`
    PasswordHash  *string         `gorm:"type:varchar(255)"`
    ExpiresAt     *time.Time
    DownloadCount int             `gorm:"default:0"`
    MaxDownloads  *int
    CreatedAt     time.Time
    UpdatedAt     time.Time

    // Relations
    File    File `gorm:"foreignKey:FileID"`
    Creator User `gorm:"foreignKey:CreatedBy"`
}

// IsExpired cek apakah link sudah kedaluwarsa
func (s *ShareLink) IsExpired() bool {
    if s.ExpiresAt == nil {
        return false
    }
    return time.Now().After(*s.ExpiresAt)
}

// IsDownloadLimitReached cek apakah download sudah mencapai batas
func (s *ShareLink) IsDownloadLimitReached() bool {
    if s.MaxDownloads == nil {
        return false
    }
    return s.DownloadCount >= *s.MaxDownloads
}