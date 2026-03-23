package servicies

import (
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type AdminService struct {
	productRepo *repositories.ProductRepository
	orderRepo   *repositories.OrderRepository
}

func NewAdminService(db *gorm.DB) *AdminService {
	return &AdminService{
		productRepo: repositories.NewProductRepository(db),
		orderRepo:   repositories.NewOrderRepository(db),
	}
}

func (s *AdminService) AddProduct(product *dto.Product) (*dto.Product, error) {
	newProduct, err := s.productRepo.CreateProduct(converter.DTOToProduct(product))
	if err != nil {
		return nil, err
	}

	return converter.ProductToDTO(newProduct), nil
}

func (s *AdminService) DeleteProduct(id uint) error {
	err := s.productRepo.Delete(id)
	if err != nil {
		return err
	}

	return nil
}

func (s *AdminService) UpdateProduct(id uint, updates map[string]any) (*dto.Product, error) {
	product, err := s.productRepo.Update(id, updates)
	if err != nil {
		return nil, err
	}

	return converter.ProductToDTO(product), nil
}
