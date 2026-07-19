package admin

import (
	"errors"

	"github.com/google/uuid"

	"github.com/thesillyghoul/template/internal/user"
	"github.com/thesillyghoul/template/pkg/hash"
)

var (
	ErrUserNotFound     = errors.New("User not found")
	ErrNoUpdateFields   = errors.New("No valid fields provided for update")
	ErrEmailExists      = errors.New("Email already exists")
	ErrUsernameExists   = errors.New("Username already taken")
	ErrPasswordRequired = errors.New("Password is required")
)

type Service interface {
	GetUsers() ([]user.UserResponse, error)
	GetUser(id uuid.UUID) (*user.UserResponse, error)
	CreateUser(input user.CreateUserDTO) (*user.UserResponse, error)
	UpdateUser(id uuid.UUID, input user.UpdateUserDTO) (*user.UserResponse, error)
	DeleteUser(id uuid.UUID) error
	ResetPassword(id uuid.UUID, input user.ResetPasswordDTO) error
}

type service struct {
	repo user.Repository
}

func NewService(repo user.Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetUsers() ([]user.UserResponse, error) {
	users, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	response := make([]user.UserResponse, 0, len(users))
	for _, u := range users {
		response = append(response, u.ToResponse())
	}
	return response, nil
}

func (s *service) GetUser(id uuid.UUID) (*user.UserResponse, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound
	}

	response := u.ToResponse()
	return &response, nil
}

func (s *service) CreateUser(input user.CreateUserDTO) (*user.UserResponse, error) {
	existing, err := s.repo.FindByUsernameOrEmail(input.Username, input.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		if existing.Email == input.Email {
			return nil, ErrEmailExists
		}
		if existing.Username == input.Username {
			return nil, ErrUsernameExists
		}
	}

	hashedPassword, err := hash.Hash(input.Password)
	if err != nil {
		return nil, err
	}

	newUser := &user.User{
		Name:     input.Name,
		Username: input.Username,
		Email:    input.Email,
		Password: hashedPassword,
		Role:     input.Role,
	}
	if newUser.Role == "" {
		newUser.Role = user.RoleStandard
	}

	if err = s.repo.Create(newUser); err != nil {
		return nil, err
	}

	response := newUser.ToResponse()
	return &response, nil
}

func (s *service) UpdateUser(id uuid.UUID, input user.UpdateUserDTO) (*user.UserResponse, error) {
	fields := make(map[string]interface{})
	if input.Name != nil {
		fields["name"] = *input.Name
	}
	if input.Email != nil {
		fields["email"] = *input.Email
	}
	if input.Username != nil {
		fields["username"] = *input.Username
	}
	if input.Role != nil {
		fields["role"] = *input.Role
	}

	if len(fields) == 0 {
		return nil, ErrNoUpdateFields
	}

	if email, ok := fields["email"].(string); ok {
		existing, err := s.repo.FindByEmail(email)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, ErrEmailExists
		}
	}

	if username, ok := fields["username"].(string); ok {
		existing, err := s.repo.FindByUsername(username)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != id {
			return nil, ErrUsernameExists
		}
	}

	if err := s.repo.UpdateFields(id, fields); err != nil {
		return nil, err
	}

	updatedUser, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if updatedUser == nil {
		return nil, ErrUserNotFound
	}

	response := updatedUser.ToResponse()
	return &response, nil
}

func (s *service) DeleteUser(id uuid.UUID) error {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}
	return s.repo.Delete(id)
}

func (s *service) ResetPassword(id uuid.UUID, input user.ResetPasswordDTO) error {
	if input.Password == "" {
		return ErrPasswordRequired
	}

	u, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}

	hashedPassword, err := hash.Hash(input.Password)
	if err != nil {
		return err
	}
	return s.repo.UpdateFields(id, map[string]interface{}{"password": hashedPassword})
}
