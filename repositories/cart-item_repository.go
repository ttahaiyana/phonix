package repositories

import (
	"errors"
	"fmt"

	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

type CartItemRepository struct {
	db *gorm.DB
}

func NewCartItemRepository(db *gorm.DB) *CartItemRepository {
	return &CartItemRepository{db: db}
}

func (r *CartItemRepository) Add(userID, productID, quantity uint) (*model.CartItem, error) {
	op := "CartItemRepository.Add: "

	var product model.Product

	if err := r.db.Model(model.Product{}).First(&product, productID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf(op+"%w", apperrors.NotFoundError{Msg: "record not found"})
		}
		return nil, fmt.Errorf(op+"%w", err)
	}

	if quantity > product.Stock {
		return nil, fmt.Errorf(op+"%w",
			apperrors.BadRequestError{Msg: "quantity exceeds stock"})
	}

	cartItem := model.CartItem{
		UserID:    userID,
		ProductID: product.ID,
		Quantity:  quantity,
	}

	if err := r.db.Create(&cartItem).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	if err := r.db.Preload("Product").First(&cartItem, cartItem.ID).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return &cartItem, nil
}

func (r *CartItemRepository) Delete(userID uint, id uint) error {
	op := "CartItemRepository.Delete: "

	result := r.db.
		Where("user_id = ? AND id = ?", userID, id).
		Delete(&model.CartItem{})

	if result.Error != nil {
		return fmt.Errorf(op+"%w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf(op+"%w",
			apperrors.NotFoundError{Msg: "record not found"})
	}

	return nil
}

func (r *CartItemRepository) GetAll(userID uint) ([]model.CartItem, error) {
	op := "CartItemRepository.GetAll: "

	var items []model.CartItem

	result := r.db.Preload("Product").
		Where("user_id = ?", userID).
		Find(&items)

	if result.Error != nil {
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	return items, nil
}

func (r *CartItemRepository) UpdateQuantity(userID uint, itemID uint, quantity uint) (*model.CartItem, error) {
	op := "CartItemRepository.UpdateQuantity: "

	var item model.CartItem

	result := r.db.Model(&model.CartItem{}).
		Preload("Product").
		Where("user_id = ? AND id = ?", userID, itemID).
		Update("quantity", quantity).
		Find(&item)

	if result.Error != nil {
		return nil, fmt.Errorf(op+"%w", result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf(op+"%w",
			apperrors.NotFoundError{Msg: "record not found"})
	}

	return &item, nil
}

func (r *CartItemRepository) DeleteAll(userID uint) error {
	op := "CartItemRepository.DeleteAll: "

	result := r.db.
		Where("user_id = ?", userID).
		Delete(&model.CartItem{})

	if result.Error != nil {
		return fmt.Errorf(op+"%w", result.Error)
	}

	return nil
}
