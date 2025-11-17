package repository

import "github.com/mytheresa/go-hiring-challenge/models"

type ProductsRepo interface {
	GetAllProducts() ([]models.Product, error)
	GetProductsByFilters(offset, limit int, categoryCode string, priceLessThan *float64) ([]models.Product, int64, error)
	GetProductByCode(code string) (*models.Product, error)
}

type CategoriesRepo interface {
	GetAllCategories() ([]models.Category, error)
	CreateCategory(category *models.Category) (*models.Category, error)
	GetCategoryByCode(code string) (*models.Category, error)
}
