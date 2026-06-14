package service

import (
    "file-storage/internal/model"
    "file-storage/internal/repository"
    "file-storage/pkg/hasher"
    jwtpkg "file-storage/pkg/jwt"
    "errors"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type AuthService interface {
    Register(email, password, displayName string) (*model.User, error)
    Login(email, password string) (string, error)
}

type authService struct {
    userRepo repository.UserRepository
    jwtSvc   *jwtpkg.JWTService
}

func NewAuthService(userRepo repository.UserRepository, jwtSvc *jwtpkg.JWTService) AuthService {
    return &authService{userRepo, jwtSvc}
}

func (s *authService) Register(email, password, displayName string) (*model.User, error) {
    _, err := s.userRepo.FindByEmail(email)
    if err == nil {
        return nil, errors.New("email already registered")
    }
    if !errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, err
    }

    hash, err := hasher.HashPassword(password)
    if err != nil {
        return nil, err
    }

    user := &model.User{
        ID:           uuid.New(),
        Email:        email,
        PasswordHash: hash,
        DisplayName:  displayName,
    }

    if err := s.userRepo.Create(user); err != nil {
        return nil, err
    }
    return user, nil
}

func (s *authService) Login(email, password string) (string, error) {
    user, err := s.userRepo.FindByEmail(email)
    if err != nil {
        return "", errors.New("invalid email or password")
    }
    if !hasher.CheckPassword(password, user.PasswordHash) {
        return "", errors.New("invalid email or password")
    }
    return s.jwtSvc.Generate(user.ID, user.Email)
}