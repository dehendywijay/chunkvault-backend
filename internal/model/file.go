package model

import (
    "time"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type FileType string
const (
    FileTypeFile   FileType = "file"
    FileTypeFolder FileType = "folder"
)

type File struct {
    ID             uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    UserID         uuid.UUID      `gorm:"type:uuid;not null;index"`
    ParentFolderID *uuid.UUID     `gorm:"type:uuid;index"`
    Name           string         `gorm:"type:varchar(255);not null"`
    Type           FileType       `gorm:"type:varchar(10);not null;default:'file'"`
    MimeType       string         `gorm:"type:varchar(100)"`
    SizeBytes      int64          `gorm:"default:0"`
    CreatedAt      time.Time
    UpdatedAt      time.Time
    DeletedAt      gorm.DeletedAt `gorm:"index"`

    // Relations
	User         User          `gorm:"foreignKey:UserID"`
    ParentFolder *File         `gorm:"foreignKey:ParentFolderID"`
    Versions     []FileVersion `gorm:"foreignKey:FileID"`
    ShareLinks   []ShareLink   `gorm:"foreignKey:FileID"`
}