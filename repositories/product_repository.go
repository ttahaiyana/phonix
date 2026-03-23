package repositories

import (
	"fmt"

	"github.com/ttahaiyana/phonix/apperrors"
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) CreateProduct(product *model.Product) (*model.Product, error) {
	op := "ProductRepository.Create: "

	if err := r.db.Create(product).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return product, nil
}

func (r *ProductRepository) Get(id uint) (*model.Product, error) {
	op := "ProductRepository.Get: "

	product, err := r.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return product, nil
}

func (r *ProductRepository) GetAll(filter *dto.ProductFilter) ([]model.Product, error) {
	op := "ProductRepository.GetAll: "

	tx := r.db

	if len(filter.Brands) > 0 {
		tx = tx.Where("brand IN ?", filter.Brands)
	}
	if len(filter.Colors) > 0 {
		tx = tx.Where("color IN ?", filter.Colors)
	}
	if filter.MinPrice > 0 {
		tx = tx.Where("price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		tx = tx.Where("price <= ?", filter.MaxPrice)
	}
	if len(filter.ScreenSize) > 0 {
		tx = tx.Where("screen_size IN ?", filter.ScreenSize)
	}
	if len(filter.Storage) > 0 {
		tx = tx.Where("storage IN ?", filter.Storage)
	}

	if filter.Sort == "desc" {
		tx = tx.Order("price DESC")
	} else {
		tx = tx.Order("price ASC")
	}

	tx = tx.Limit(filter.Limit).Offset(filter.Offset)

	var products []model.Product
	if err := tx.Find(&products).Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	return products, nil
}

func (r *ProductRepository) Update(id uint, fieldsToUpdate map[string]any) (*model.Product, error) {
	op := "ProductRepository.Update: "

	var product model.Product

	result := r.db.Model(&model.Product{}).
		Where("id = ?", id).
		Clauses(clause.Returning{}).
		Updates(fieldsToUpdate).
		Scan(&product)

	if err := result.Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf(
			op+"%w", apperrors.NotFoundError{Msg: "record not found"},
		)
	}

	return &product, nil
}

func (r *ProductRepository) Delete(id uint) error {
	op := "ProductRepository.Delete: "

	result := r.db.Delete(&model.Product{}, id)
	if result.Error != nil {
		return fmt.Errorf(op+"%w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf(op+"%w", apperrors.NotFoundError{Msg: "record not found"})
	}

	return nil
}

func (r *ProductRepository) Search(search string) ([]model.Product, error) {
	op := "ProductRepository.Search: "

	var products []model.Product

	pattern := fmt.Sprintf("%%%s%%", search)
	result := r.db.Where("name ILIKE ?", pattern).Find(&products)

	if err := result.Error; err != nil {
		return nil, fmt.Errorf(op+"%w", err)
	}

	if result.RowsAffected == 0 {
		return nil, fmt.Errorf(op+"%w",
			apperrors.NotFoundError{Msg: "record not found"})
	}

	return products, nil
}

func (r *ProductRepository) GetByID(id uint) (*model.Product, error) {
	op := "ProductRepository.GetByID: "

	var product model.Product
	err := r.db.Where("id = ?", id).First(&product).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf(op+"%w",
				apperrors.NotFoundError{Msg: "record not found"})
		}
		return nil, fmt.Errorf(op+"%w", err)
	}

	return &product, nil
}
