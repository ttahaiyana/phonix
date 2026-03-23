package servicies

import (
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type CatalogService struct {
	productRepo *repositories.ProductRepository
}

func NewCatalogService(db *gorm.DB) *CatalogService {
	return &CatalogService{
		productRepo: repositories.NewProductRepository(db),
	}
}

func (s *CatalogService) GetAllProducts(filter *dto.ProductFilter) ([]dto.Product, error) {
	products, err := s.productRepo.GetAll(filter)
	if err != nil {
		return nil, err
	}

	productsDTO := make([]dto.Product, len(products))
	for i := range len(products) {
		productsDTO[i] = *converter.ProductToDTO(&products[i])
	}

	return productsDTO, nil
}

func (s *CatalogService) GetProduct(id uint) (*dto.Product, error) {
	product, err := s.productRepo.Get(id)
	if err != nil {
		return nil, err
	}

	return converter.ProductToDTO(product), nil
}

func (s *CatalogService) SearchProductByName(search string) ([]dto.Product, error) {
	products, err := s.productRepo.Search(search)
	if err != nil {
		return nil, err
	}

	productsDTO := make([]dto.Product, len(products))
	for i := range len(products) {
		productsDTO[i] = *converter.ProductToDTO(&products[i])
	}

	return productsDTO, nil
}
