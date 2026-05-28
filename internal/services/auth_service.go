package services

import (
    "errors"
    "time"

    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/dto"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/models"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/repositories"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/utils"
)

// AuthService handles authentication business logic.
type AuthService interface {
    Register(input dto.RegisterRequest) (*dto.AuthResponse, error)
    Login(input dto.LoginRequest) (*dto.AuthResponse, error)
}

type authService struct {
    userRepo    repositories.UserRepository
    jwtProvider utils.JWTProvider
}

// NewAuthService creates a new authentication service.
func NewAuthService(userRepo repositories.UserRepository, jwtProvider utils.JWTProvider) AuthService {
    return &authService{
        userRepo:    userRepo,
        jwtProvider: jwtProvider,
    }
}

func (s *authService) Register(input dto.RegisterRequest) (*dto.AuthResponse, error) {
    existing, err := s.userRepo.FindByEmail(input.Email)
    if err != nil {
        return nil, err
    }
    if existing != nil {
        return nil, errors.New("email already registered")
    }

    hashedPassword, err := utils.HashPassword(input.Password)
    if err != nil {
        return nil, err
    }

    user := &models.User{
        Name:     input.Name,
        Email:    input.Email,
        Password: hashedPassword,
    }

    if err := s.userRepo.Create(user); err != nil {
        return nil, err
    }

    token, err := s.jwtProvider.GenerateToken(user.ID)
    if err != nil {
        return nil, err
    }

    return &dto.AuthResponse{
        Token: token,
        User: dto.UserResponse{
            ID:        user.ID,
            Name:      user.Name,
            Email:     user.Email,
            CreatedAt: user.CreatedAt.Format(time.RFC3339),
            UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
        },
    }, nil
}

func (s *authService) Login(input dto.LoginRequest) (*dto.AuthResponse, error) {
    user, err := s.userRepo.FindByEmail(input.Email)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, errors.New("invalid email or password")
    }

    if err := utils.ComparePassword(user.Password, input.Password); err != nil {
        return nil, errors.New("invalid email or password")
    }

    token, err := s.jwtProvider.GenerateToken(user.ID)
    if err != nil {
        return nil, err
    }

    return &dto.AuthResponse{
        Token: token,
        User: dto.UserResponse{
            ID:        user.ID,
            Name:      user.Name,
            Email:     user.Email,
            CreatedAt: user.CreatedAt.Format(time.RFC3339),
            UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
        },
    }, nil
}
