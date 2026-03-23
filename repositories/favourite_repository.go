package repositories

import (
	"fmt"

	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

type FavoritesRepository struct {
	db *gorm.DB
}

func NewFavoritesRepository(db *gorm.DB) *FavoritesRepository {
	return &FavoritesRepository{db: db}
}

func (r *FavoritesRepository) Add(userID, productID uint) (*model.Favorite, error) {
	op := "FavoriteRepository.Add: "

	exists, err := r.Exists(userID, productID)
	if err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}
	if exists {
		return nil, apperrors.BadRequestError{Msg: "already in favorites"}
	}

	fav := model.Favorite{
		UserID:    userID,
		ProductID: productID,
	}

	if err := r.db.Create(&fav).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	if err := r.db.Preload("Product").First(&fav, fav.ID).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return &fav, nil
}

func (r *FavoritesRepository) Delete(userID, productID uint) error {
	op := "FavoriteRepository.Delete: "

	exists, err := r.Exists(userID, productID)
	if err != nil {
		return fmt.Errorf(op+"%w", err)
	}
	if !exists {
		return fmt.Errorf(op+"%w",
			apperrors.NotFoundError{Msg: "record not found"},
		)
	}

	result := r.db.
		Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&model.Favorite{})
	if result.Error != nil {
		return fmt.Errorf(op+"%w", result.Error)
	}

	return nil
}

func (r *FavoritesRepository) GetAll(userID uint) ([]model.Favorite, error) {
	op := "FavoriteRepository.GetAll: "

	var favs []model.Favorite

	if err := r.db.Joins("JOIN products ON products.id = favorites.product_id AND products.deleted_at IS NULL").
		Where("favorites.user_id = ?", userID).
		Preload("Product").
		Find(&favs).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return favs, nil
}

func (r *FavoritesRepository) Exists(userID, productID uint) (bool, error) {
	op := "FavoriteRepository.Exists: "

	var count int64
	if err := r.db.
		Model(&model.Favorite{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf(op+"%w", err)
	}

	return count > 0, nil
}
