package model

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID                 uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    Email              string     `gorm:"type:varchar(255);uniqueIndex;not null"`
    PasswordHash       string     `gorm:"type:varchar(255);not null"`
    DisplayName        string     `gorm:"type:varchar(100)"`
    StorageQuotaBytes  int64      `gorm:"default:5368709120"`
    StorageUsedBytes   int64      `gorm:"default:0"`
    CreatedAt          time.Time
    UpdatedAt          time.Time
    DeletedAt          gorm.DeletedAt `gorm:"index"`
}