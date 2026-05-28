package services

import (
    "errors"
    "time"

    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/dto"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/models"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/repositories"
    "github.com/poonchub_nanawan/Golong-Example-Backend/internal/utils"
)

// UserService handles user profile and catalog business logic.
type UserService interface {
    GetProfile(userID uint) (*dto.UserResponse, error)
    UpdateProfile(userID uint, input dto.UpdateUserRequest) (*dto.UserResponse, error)
    DeleteUser(userID uint) error
    GetAllUsers() ([]dto.UserResponse, error)
}

type userService struct {
    userRepo repositories.UserRepository
}

// NewUserService creates a new user service.
func NewUserService(userRepo repositories.UserRepository) UserService {
    return &userService{userRepo: userRepo}
}

func (s *userService) GetProfile(userID uint) (*dto.UserResponse, error) {
    user, err := s.userRepo.FindByID(userID)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, errors.New("user not found")
    }

    return mapUserToResponse(user), nil
}

func (s *userService) UpdateProfile(userID uint, input dto.UpdateUserRequest) (*dto.UserResponse, error) {
    user, err := s.userRepo.FindByID(userID)
    if err != nil {
        return nil, err
    }
    if user == nil {
        return nil, errors.New("user not found")
    }

    if input.Email != "" && input.Email != user.Email {
        existing, err := s.userRepo.FindByEmail(input.Email)
        if err != nil {
            return nil, err
        }
        if existing != nil {
            return nil, errors.New("email already in use")
        }
        user.Email = input.Email
    }

    if input.Name != "" {
        user.Name = input.Name
    }

    if input.Password != "" {
        hashedPassword, err := utils.HashPassword(input.Password)
        if err != nil {
            return nil, err
        }
        user.Password = hashedPassword
    }

    user.UpdatedAt = time.Now().UTC()
    if err := s.userRepo.Update(user); err != nil {
        return nil, err
    }

    return mapUserToResponse(user), nil
}

func (s *userService) DeleteUser(userID uint) error {
    user, err := s.userRepo.FindByID(userID)
    if err != nil {
        return err
    }
    if user == nil {
        return errors.New("user not found")
    }
    return s.userRepo.Delete(user)
}

func (s *userService) GetAllUsers() ([]dto.UserResponse, error) {
    users, err := s.userRepo.FetchAll()
    if err != nil {
        return nil, err
    }

    result := make([]dto.UserResponse, 0, len(users))
    for _, user := range users {
        result = append(result, *mapUserToResponse(&user))
    }
    return result, nil
}

func mapUserToResponse(user *models.User) *dto.UserResponse {
    return &dto.UserResponse{
        ID:        user.ID,
        Name:      user.Name,
        Email:     user.Email,
        CreatedAt: user.CreatedAt.Format(time.RFC3339),
        UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
    }
}
