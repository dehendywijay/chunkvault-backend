package handler_test

import (
	"io"
	"time"

	"file-storage/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type mockAuthService struct{ mock.Mock }

func (m *mockAuthService) Register(email, password, displayName string) (*model.User, error) {
	args := m.Called(email, password, displayName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *mockAuthService) Login(email, password string) (string, error) {
	args := m.Called(email, password)
	return args.String(0), args.Error(1)
}

type mockFileService struct{ mock.Mock }

func (m *mockFileService) Upload(userID uuid.UUID, name, mimeType string, r io.Reader, size int64) (*model.FileVersion, error) {
	args := m.Called(userID, name, mimeType, r, size)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.FileVersion), args.Error(1)
}

func (m *mockFileService) Download(fileID uuid.UUID) (io.Reader, *model.FileVersion, error) {
	args := m.Called(fileID)
	var reader io.Reader
	if v := args.Get(0); v != nil {
		reader = v.(io.Reader)
	}
	var version *model.FileVersion
	if v := args.Get(1); v != nil {
		version = v.(*model.FileVersion)
	}
	return reader, version, args.Error(2)
}

func (m *mockFileService) ListFiles(userID uuid.UUID, parentID *uuid.UUID) ([]model.File, error) {
	args := m.Called(userID, parentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.File), args.Error(1)
}

func (m *mockFileService) DeleteFile(userID, fileID uuid.UUID) error {
	args := m.Called(userID, fileID)
	return args.Error(0)
}

type mockShareService struct{ mock.Mock }

func (m *mockShareService) CreateLink(
	fileID, userID uuid.UUID,
	permission model.SharePermission,
	password *string,
	expiresAt *time.Time,
	maxDownloads *int,
) (*model.ShareLink, error) {
	args := m.Called(fileID, userID, permission, password, expiresAt, maxDownloads)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.ShareLink), args.Error(1)
}

func (m *mockShareService) AccessLink(token string, password *string) (*model.ShareLink, error) {
	args := m.Called(token, password)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.ShareLink), args.Error(1)
}

func (m *mockShareService) RevokeLink(token string, userID uuid.UUID) error {
	args := m.Called(token, userID)
	return args.Error(0)
}
