package servicies

import (
	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type CartService struct {
	cartRepo    *repositories.CartItemRepository
	productRepo *repositories.ProductRepository
}

func NewCartService(db *gorm.DB) *CartService {
	return &CartService{
		cartRepo:    repositories.NewCartItemRepository(db),
		productRepo: repositories.NewProductRepository(db),
	}
}

func (s *CartService) GetAllFromCart(userID uint) ([]dto.CartItemResp, error) {
	items, err := s.cartRepo.GetAll(userID)
	if err != nil {
		return nil, err
	}

	itemsDTO := make([]dto.CartItemResp, len(items))
	for i := range len(items) {
		itemsDTO[i] = *converter.CartItemToDTO(&items[i])
	}

	return itemsDTO, nil
}

func (s *CartService) AddItemToCart(userID, productID, quantity uint) (*dto.CartItemResp, error) {
	item, err := s.cartRepo.Add(userID, productID, quantity)
	if err != nil {
		return nil, err
	}

	return converter.CartItemToDTO(item), nil
}

func (s *CartService) UpdateItemQuantity(userID uint, itemID uint, quantity int) (*dto.CartItemResp, error) {
	if quantity <= 0 {
		return nil, apperrors.BadRequestError{Msg: "quantity must be positive"}
	}

	product, err := s.productRepo.GetByID(itemID)
	if err != nil {
		return nil, err
	}

	if quantity > int(product.Stock) {
		return nil, apperrors.BadRequestError{Msg: "quantity is out of stock"}
	}

	item, err := s.cartRepo.UpdateQuantity(userID, itemID, uint(quantity))
	if err != nil {
		return nil, err
	}

	return converter.CartItemToDTO(item), nil
}

func (s *CartService) DeleteItemFromCart(userId uint, id uint) error {
	err := s.cartRepo.Delete(userId, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *CartService) DeleteAllFromCart(userID uint) error {
	err := s.cartRepo.DeleteAll(userID)
	if err != nil {
		return err
	}

	return nil
}
