package auth

import (
	"errors"

	"github.com/google/uuid"

	"github.com/thesillyghoul/template/internal/user"
	"github.com/thesillyghoul/template/pkg/hash"
	"github.com/thesillyghoul/template/pkg/token"
)

var (
	ErrUserExists           = errors.New("User already exists")
	ErrEmailExists          = errors.New("Email already exists")
	ErrUsernameExists       = errors.New("Username already taken")
	ErrInvalidCredentials   = errors.New("Invalid credentials")
	ErrRefreshTokenRequired = errors.New("Refresh token required")
	ErrInvalidRefreshToken  = errors.New("Invalid or expired refresh token")
	ErrRevokedRefreshToken  = errors.New("Unvalid or revoked refresh token")
	ErrUserNotFound         = errors.New("User not found")
)

type Service interface {
	Register(input user.RegisterDTO) error
	Login(input user.LoginDTO) (string, string, error)
	Refresh(refreshToken string) (string, string, error)
	Logout(userID uuid.UUID) error
}

type service struct {
	repo user.Repository
	tm   *token.Manager
}

func NewService(repo user.Repository, tm *token.Manager) Service {
	return &service{repo: repo, tm: tm}
}

func (s *service) Register(input user.RegisterDTO) error {
	existingUser, err := s.repo.FindByUsernameOrEmail(input.Username, input.Email)
	if err != nil {
		return err
	}
	if existingUser != nil {
		if existingUser.Email == input.Email {
			return ErrEmailExists
		}
		if existingUser.Username == input.Username {
			return ErrUsernameExists
		}
		return ErrUserExists
	}

	hashedPassword, err := hash.Hash(input.Password)
	if err != nil {
		return err
	}

	newUser := &user.User{
		Username: input.Username,
		Email:    input.Email,
		Password: hashedPassword,
		Role:     user.RoleStandard,
	}
	return s.repo.Create(newUser)
}

func (s *service) Login(input user.LoginDTO) (string, string, error) {
	u, err := s.repo.FindByUsername(input.Username)
	if err != nil {
		return "", "", err
	}
	if u == nil {
		return "", "", ErrInvalidCredentials
	}

	valid, err := hash.Verify(input.Password, u.Password)
	if err != nil || !valid {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err := s.tm.GenerateAccessToken(u.ID.String(), u.Username, u.Role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.tm.GenerateRefreshToken(u.ID.String(), u.Username, u.Role)
	if err != nil {
		return "", "", err
	}

	if err = s.repo.SaveRefreshToken(u.ID, refreshToken); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func (s *service) Refresh(refreshToken string) (string, string, error) {
	if refreshToken == "" {
		return "", "", ErrRefreshTokenRequired
	}

	payload, err := s.tm.VerifyRefreshToken(refreshToken)
	if err != nil {
		return "", "", ErrInvalidRefreshToken
	}

	userID, err := uuid.Parse(payload.ID)
	if err != nil {
		return "", "", ErrInvalidRefreshToken
	}

	u, err := s.repo.FindByID(userID)
	if err != nil {
		return "", "", err
	}
	if u == nil {
		return "", "", ErrUserNotFound
	}

	if u.RefreshToken == nil || *u.RefreshToken != refreshToken {
		return "", "", ErrRevokedRefreshToken
	}

	newAccessToken, err := s.tm.GenerateAccessToken(u.ID.String(), u.Username, u.Role)
	if err != nil {
		return "", "", err
	}

	newRefreshToken, err := s.tm.GenerateRefreshToken(u.ID.String(), u.Username, u.Role)
	if err != nil {
		return "", "", err
	}

	if err = s.repo.SaveRefreshToken(u.ID, newRefreshToken); err != nil {
		return "", "", err
	}
	return newAccessToken, newRefreshToken, nil
}

func (s *service) Logout(userID uuid.UUID) error {
	return s.repo.ClearRefreshToken(userID)
}
