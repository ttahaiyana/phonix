package repositories

import (
	"errors"
	"fmt"

	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) GetByID(id uint) (*model.User, error) {
	op := "UserRepository.Get: "

	var user model.User
	result := r.db.First(&user, id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf(
				op+"%w", apperrors.NotFoundError{Msg: "record not found"},
			)
		}
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	return &user, nil
}

func (r *UserRepository) Update(id uint, updates map[string]any) (*model.User, error) {
	op := "UserRepository.UpdateUser: "

	user, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	result := r.db.Model(&user).Updates(updates)
	if result.Error != nil {
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	return user, nil
}

func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	op := "UserRepository.GetByEmail: "

	var user model.User

	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf(
				op+"%w", apperrors.NotFoundError{Msg: "record not found"},
			)
		}
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	return &user, nil
}

func (r *UserRepository) GetByPhone(phone string) (*model.User, error) {
	op := "UserRepository.FindByPhone: "

	var user model.User

	result := r.db.Where("phone = ?", phone).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf(
				op+"%w", apperrors.NotFoundError{Msg: "record not found"},
			)
		}
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	return &user, nil
}

func (r *UserRepository) Create(user *model.User) (*model.User, error) {
	op := "UserRepository.CreateUser: "

	if err := r.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return user, nil
}
