package servicies

import (
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type ProfileService struct {
	userRepo repositories.UserRepository
}

func NewProfileService(db *gorm.DB) *ProfileService {
	return &ProfileService{
		userRepo: *repositories.NewUserRepository(db),
	}
}

func (s *ProfileService) GetProfile(userID uint) (*dto.Profile, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	return converter.UserToProfile(user), nil
}

func (s *ProfileService) UpdateProfile(userID uint, updates map[string]any) (*dto.Profile, error) {
	user, err := s.userRepo.Update(userID, updates)
	if err != nil {
		return nil, err
	}

	return converter.UserToProfile(user), err
}
