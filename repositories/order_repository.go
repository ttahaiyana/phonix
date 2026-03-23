package repositories

import (
	"fmt"

	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) Get(userID, orderID uint) (*model.Order, error) {
	op := "OrderRepository.Get: "

	var order model.Order

	result := r.db.Preload("Address").
		Preload("Items.Product").
		Where("user_id = ? AND id = ?", userID, orderID).
		Find(&order)

	if err := result.Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf(op+"%w",
			apperrors.NotFoundError{Msg: "record not found"})
	}

	return &order, nil
}

func (r *OrderRepository) Create(userID uint, address *model.Address, items []*model.OrderItem) (*model.Order, error) {
	op := "OrderRepository.Create: "

	order := &model.Order{
		UserID:  userID,
		Address: address,
		Items:   items,
	}

	for _, i := range items {
		order.Total += i.Price * float64(i.Quantity)
	}

	if err := r.db.Create(order).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return order, nil
}

func (r *OrderRepository) GetWithItems(userID, orderID uint) (*model.Order, error) {
	var order model.Order
	err := r.db.Preload("Items.Product").
		Preload("Address").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetAll() ([]model.Order, error) {
	op := "OrderRepository.GetAll: "

	var orders []model.Order
	if err := r.db.Preload("Address").Preload("Items").Find(&orders).Error; err != nil {
		return nil, fmt.Errorf(
			op+"%w", err,
		)
	}

	return orders, nil
}
