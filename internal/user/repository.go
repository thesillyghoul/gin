package user

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	Create(user *User) error
	FindByID(id uuid.UUID) (*User, error)
	FindByUsername(username string) (*User, error)
	FindByEmail(email string) (*User, error)
	FindByUsernameOrEmail(username, email string) (*User, error)
	FindAll() ([]User, error)
	Update(user *User) error
	UpdateFields(id uuid.UUID, fields map[string]interface{}) error
	Delete(id uuid.UUID) error
	SaveRefreshToken(id uuid.UUID, token string) error
	ClearRefreshToken(id uuid.UUID) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(u *User) error {
	return r.db.Create(u).Error
}

func (r *repository) FindByID(id uuid.UUID) (*User, error) {
	var u User
	if err := r.db.Where("id = ?", id).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByUsername(username string) (*User, error) {
	var u User
	if err := r.db.Where("username = ?", username).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByEmail(email string) (*User, error) {
	var u User
	if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindByUsernameOrEmail(username, email string) (*User, error) {
	var u User
	if err := r.db.Where("username = ? OR email = ?", username, email).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}

func (r *repository) FindAll() ([]User, error) {
	var users []User
	err := r.db.Order("created_at DESC").Find(&users).Error
	return users, err
}

func (r *repository) Update(u *User) error {
	return r.db.Save(u).Error
}

func (r *repository) UpdateFields(id uuid.UUID, fields map[string]interface{}) error {
	return r.db.Model(&User{}).Where("id = ?", id).Updates(fields).Error
}

func (r *repository) Delete(id uuid.UUID) error {
	return r.db.Delete(&User{}, "id = ?", id).Error
}

func (r *repository) SaveRefreshToken(id uuid.UUID, refreshToken string) error {
	return r.db.Model(&User{}).Where("id = ?", id).Update("refresh_token", refreshToken).Error
}

func (r *repository) ClearRefreshToken(id uuid.UUID) error {
	return r.db.Model(&User{}).Where("id = ?", id).Update("refresh_token", nil).Error
}
