package repository

import (
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts() ([]models.Product, error) {
	var products []models.Product
	if err := r.db.
		Preload("Variants").
		Preload("Category").
		Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// GetProductsByFilters returns products with pagination and filtering support
func (r *ProductsRepository) GetProductsByFilters(offset, limit int, categoryCode string, priceLessThan *float64) ([]models.Product, int64, error) {
	var products []models.Product
	var total int64

	query := r.db.Model(&models.Product{})

	if categoryCode != "" {
		query = query.Where("category_id IN (SELECT id FROM categories WHERE code = ?)", categoryCode)
	}

	if priceLessThan != nil {
		query = query.Where("price < ?", decimal.NewFromFloat(*priceLessThan))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.
		Offset(offset).
		Limit(limit).
		Preload("Variants").
		Preload("Category").
		Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// GetProductByCode returns a single product by its code
func (r *ProductsRepository) GetProductByCode(code string) (*models.Product, error) {
	var product models.Product
	if err := r.db.
		Where("code = ?", code).
		Preload("Variants").
		Preload("Category").
		First(&product).Error; err != nil {
		return nil, err
	}
	return &product, nil
}
