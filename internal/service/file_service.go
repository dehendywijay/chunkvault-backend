package service

import (
    "bytes"
    "crypto/sha256"
    "file-storage/internal/model"
    "file-storage/internal/repository"
    "file-storage/pkg/chunker"
    "file-storage/pkg/storage"
    "fmt"
    "io"
    "time"

    "github.com/google/uuid"
)

type FileService interface {
    Upload(userID uuid.UUID, name, mimeType string, r io.Reader, size int64) (*model.FileVersion, error)
    Download(fileID uuid.UUID) (io.Reader, *model.FileVersion, error)
    ListFiles(userID uuid.UUID, parentID *uuid.UUID) ([]model.File, error)
    DeleteFile(userID, fileID uuid.UUID) error
}

type fileService struct {
    fileRepo    repository.FileRepository
    versionRepo repository.VersionRepository
    chunkRepo   repository.ChunkRepository
    nodeRepo    repository.NodeRepository
    userRepo    repository.UserRepository
    store       storage.Store
    chunkSize   int64
}

func NewFileService(
    fileRepo repository.FileRepository,
    versionRepo repository.VersionRepository,
    chunkRepo repository.ChunkRepository,
    nodeRepo repository.NodeRepository,
    userRepo repository.UserRepository,
    store storage.Store,
    chunkSize int64,
) FileService {
    return &fileService{fileRepo, versionRepo, chunkRepo, nodeRepo, userRepo, store, chunkSize}
}

func (s *fileService) Upload(userID uuid.UUID, name, mimeType string, r io.Reader, size int64) (*model.FileVersion, error) {
    user, err := s.userRepo.FindByID(userID)
    if err != nil {
        return nil, err
    }
    if user.StorageUsedBytes+size > user.StorageQuotaBytes {
        return nil, fmt.Errorf("storage quota exceeded")
    }

    data, err := io.ReadAll(r)
    if err != nil {
        return nil, err
    }

    h := sha256.Sum256(data)
    checksum := fmt.Sprintf("%x", h)

    file := &model.File{
        ID:        uuid.New(),
        UserID:    userID,
        Name:      name,
        Type:      model.FileTypeFile,
        MimeType:  mimeType,
        SizeBytes: size,
    }
    if err := s.fileRepo.Create(file); err != nil {
        return nil, err
    }

    latest, _ := s.versionRepo.LatestVersion(file.ID)
    nextVersion := 1
    if latest != nil {
        nextVersion = latest.VersionNumber + 1
    }

    version := &model.FileVersion{
        ID:            uuid.New(),
        FileID:        file.ID,
        VersionNumber: nextVersion,
        SizeBytes:     size,
        Checksum:      checksum,
        UploadedBy:    userID,
        CreatedAt:     time.Now(),
    }
    if err := s.versionRepo.Create(version); err != nil {
        return nil, err
    }

    chunks, err := chunker.Split(bytes.NewReader(data), s.chunkSize)
    if err != nil {
        return nil, err
    }

    nodes, err := s.nodeRepo.FindHealthy()
    if err != nil || len(nodes) == 0 {
        return nil, fmt.Errorf("no healthy storage nodes available")
    }
    node := pickLeastUsed(nodes)

    var chunkRecords []model.Chunk
    for _, c := range chunks {
        chunkID := uuid.New()

        if err := s.store.PutChunk(chunkID.String(), c.Data); err != nil {
            return nil, fmt.Errorf("failed to store chunk %d: %w", c.Index, err)
        }

        chunkRecords = append(chunkRecords, model.Chunk{
            ID:            chunkID,
            VersionID:     version.ID,
            ChunkIndex:    c.Index,
            SizeBytes:     c.Size,
            Checksum:      c.Checksum,
            StorageNodeID: node.ID,
            Status:        model.ChunkStatusStored,
        })
    }
    if err := s.chunkRepo.CreateBatch(chunkRecords); err != nil {
        return nil, err
    }

    _ = s.nodeRepo.UpdateUsed(node.ID, size)
    _ = s.userRepo.UpdateStorageUsed(userID, size)

    return version, nil
}

func (s *fileService) Download(fileID uuid.UUID) (io.Reader, *model.FileVersion, error) {
    version, err := s.versionRepo.LatestVersion(fileID)
    if err != nil {
        return nil, nil, err
    }

    chunks, err := s.chunkRepo.FindByVersionID(version.ID)
    if err != nil {
        return nil, nil, err
    }

    var buf bytes.Buffer
    for _, c := range chunks {
        data, err := s.store.GetChunk(c.ID.String())
        if err != nil {
            return nil, nil, fmt.Errorf("failed to fetch chunk %d: %w", c.ChunkIndex, err)
        }
        buf.Write(data)
    }

    return &buf, version, nil
}

func (s *fileService) ListFiles(userID uuid.UUID, parentID *uuid.UUID) ([]model.File, error) {
    return s.fileRepo.FindByUserID(userID, parentID)
}

func (s *fileService) DeleteFile(userID, fileID uuid.UUID) error {
    file, err := s.fileRepo.FindByID(fileID)
    if err != nil {
        return err
    }
    if file.UserID != userID {
        return fmt.Errorf("forbidden")
    }
    return s.fileRepo.SoftDelete(fileID)
}

func pickLeastUsed(nodes []model.StorageNode) model.StorageNode {
    best := nodes[0]
    for _, n := range nodes[1:] {
        if n.UsedPercent() < best.UsedPercent() {
            best = n
        }
    }
    return best
}
