package user

import (
	"errors"

	"github.com/google/uuid"

	"github.com/thesillyghoul/template/pkg/hash"
)

var (
	ErrUserNotFound             = errors.New("User not found")
	ErrAuthenticationRequired   = errors.New("Authentication required")
	ErrNoUpdateFields           = errors.New("No valid fields provided for update")
	ErrIncorrectCurrentPassword = errors.New("Incorrect current password")
	ErrEmailExists              = errors.New("Email already exists")
	ErrUsernameExists           = errors.New("Username already taken")
)

type Service interface {
	GetProfile(username string, requesterID uuid.UUID, requesterRole string) (interface{}, error)
	UpdateProfile(id uuid.UUID, input UpdateProfileDTO) (*UserResponse, error)
	DeleteProfile(id uuid.UUID) error
	ChangePassword(id uuid.UUID, input ChangePasswordDTO) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetProfile(username string, requesterID uuid.UUID, requesterRole string) (interface{}, error) {
	targetUser, err := s.repo.FindByUsername(username)
	if err != nil {
		return nil, err
	}
	if targetUser == nil {
		return nil, ErrUserNotFound
	}

	if requesterID == targetUser.ID || requesterRole == RoleAdmin {
		return targetUser.ToResponse(), nil
	}
	return targetUser.ToPublicResponse(), nil
}

func (s *service) UpdateProfile(id uuid.UUID, input UpdateProfileDTO) (*UserResponse, error) {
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

func (s *service) DeleteProfile(id uuid.UUID) error {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}
	return s.repo.Delete(id)
}

func (s *service) ChangePassword(id uuid.UUID, input ChangePasswordDTO) error {
	u, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	if u == nil {
		return ErrUserNotFound
	}

	valid, err := hash.Verify(input.CurrentPassword, u.Password)
	if err != nil || !valid {
		return ErrIncorrectCurrentPassword
	}

	newHash, err := hash.Hash(input.NewPassword)
	if err != nil {
		return err
	}

	return s.repo.UpdateFields(id, map[string]interface{}{
		"password": newHash,
	})
}
