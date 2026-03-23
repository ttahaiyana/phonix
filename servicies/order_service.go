package servicies

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/repositories"
	"github.com/ttahaiyana/phonix/transport/converter"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
)

type OrderService struct {
	orderRepo   *repositories.OrderRepository
	productRepo *repositories.ProductRepository
	addressRepo *repositories.AddressRepository
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{
		orderRepo:   repositories.NewOrderRepository(db),
		productRepo: repositories.NewProductRepository(db),
		addressRepo: repositories.NewAddressRepository(db),
	}
}

func (s *OrderService) GetOrder(userID, id uint) (*dto.OrderResp, error) {
	order, err := s.orderRepo.Get(userID, id)
	if err != nil {
		return nil, err
	}
	return converter.OrderToDTO(order, s.productRepo), nil
}

func (s *OrderService) CreateOrder(userID uint, orderReq *dto.OrderReq) (*dto.OrderResp, error) {
	items := make([]*model.OrderItem, len(orderReq.Items))

	for i, ci := range orderReq.Items {
		product, err := s.productRepo.GetByID(ci.ProductID)
		if err != nil {
			return nil, err
		}

		items[i] = &model.OrderItem{
			ProductID: ci.ProductID,
			Quantity:  ci.Quantity,
			Price:     product.Price,
		}
	}

	addr := converter.DTOToAddress(orderReq.Address)
	addr.UserID = userID

	address, err := s.addressRepo.Add(addr)
	if err != nil {
		return nil, err
	}

	order, err := s.orderRepo.Create(userID, address, items)
	if err != nil {
		return nil, err
	}

	return converter.OrderToDTO(order, s.productRepo), nil
}
