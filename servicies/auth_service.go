package servicies

import (
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/dto"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo   *repositories.UserRepository
	jwtService *JWTService
}

func NewAuthService(db *gorm.DB, token string) *AuthService {
	return &AuthService{
		userRepo:   repositories.NewUserRepository(db),
		jwtService: NewJWTService(token),
	}
}

func (s *AuthService) Register(req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return nil, apperrors.BadRequestError{
			Msg: "email already registered",
		}
	}
	if _, err := s.userRepo.GetByPhone(req.Phone); err == nil {
		return nil, apperrors.BadRequestError{
			Msg: "phone already registered",
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        req.Email,
		Phone:        req.Phone,
		Firstname:    req.Firstname,
		Lastname:     req.Lastname,
		PasswordHash: string(hash),
		Role:         "customer",
	}

	if _, err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return &dto.RegisterResponse{
		ID:        user.ID,
		Email:     user.Email,
		Phone:     user.Phone,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
	}, nil
}

func (s *AuthService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		return nil, apperrors.NotFoundError{
			Msg: "email not found",
		}
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperrors.UnathorizedError{
			Msg: "incorrect password",
		}
	}

	access, err := s.jwtService.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	refresh, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}

func (s *AuthService) RefreshTokens(refreshToken string) (*dto.LoginResponse, error) {
	claims, err := s.jwtService.ValidateToken(refreshToken)
	if err != nil {
		return nil, err
	}

	userID := uint(claims["user_id"].(float64))
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	access, err := s.jwtService.GenerateAccessToken(userID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	refresh, err := s.jwtService.GenerateRefreshToken(userID)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}
