package service

import (
    "crypto/rand"
    "file-storage/internal/model"
    "file-storage/internal/repository"
    "file-storage/pkg/hasher"
    "encoding/hex"
    "errors"
    "time"

    "github.com/google/uuid"
)

type ShareService interface {
    CreateLink(fileID, userID uuid.UUID, permission model.SharePermission, password *string, expiresAt *time.Time, maxDownloads *int) (*model.ShareLink, error)
    AccessLink(token string, password *string) (*model.ShareLink, error)
    RevokeLink(token string, userID uuid.UUID) error
}

type shareService struct {
    shareRepo repository.ShareRepository
    fileRepo  repository.FileRepository
}

func NewShareService(shareRepo repository.ShareRepository, fileRepo repository.FileRepository) ShareService {
    return &shareService{shareRepo, fileRepo}
}

func (s *shareService) CreateLink(fileID, userID uuid.UUID, permission model.SharePermission, password *string, expiresAt *time.Time, maxDownloads *int) (*model.ShareLink, error) {
    file, err := s.fileRepo.FindByID(fileID)
    if err != nil {
        return nil, err
    }
    if file.UserID != userID {
        return nil, errors.New("forbidden")
    }

    token, err := generateToken()
    if err != nil {
        return nil, err
    }

    link := &model.ShareLink{
        ID:           uuid.New(),
        FileID:       fileID,
        Token:        token,
        CreatedBy:    userID,
        Permission:   permission,
        ExpiresAt:    expiresAt,
        MaxDownloads: maxDownloads,
    }

    if password != nil {
        hash, err := hasher.HashPassword(*password)
        if err != nil {
            return nil, err
        }
        link.PasswordHash = &hash
    }

    return link, s.shareRepo.Create(link)
}

func (s *shareService) AccessLink(token string, password *string) (*model.ShareLink, error) {
    link, err := s.shareRepo.FindByToken(token)
    if err != nil {
        return nil, errors.New("link not found")
    }
    if link.IsExpired() {
        return nil, errors.New("link has expired")
    }
    if link.IsDownloadLimitReached() {
        return nil, errors.New("download limit reached")
    }
    if link.PasswordHash != nil {
        if password == nil || !hasher.CheckPassword(*password, *link.PasswordHash) {
            return nil, errors.New("invalid password")
        }
    }
    _ = s.shareRepo.IncrementDownload(link.ID)
    return link, nil
}

func (s *shareService) RevokeLink(token string, userID uuid.UUID) error {
    link, err := s.shareRepo.FindByToken(token)
    if err != nil {
        return errors.New("link not found")
    }
    if link.CreatedBy != userID {
        return errors.New("forbidden")
    }
    return s.shareRepo.Delete(link.ID)
}

func generateToken() (string, error) {
    b := make([]byte, 32)
    _, err := rand.Read(b)
    if err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}