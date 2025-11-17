package repository_test

import (
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/mytheresa/go-hiring-challenge/repository"
	"github.com/mytheresa/go-hiring-challenge/testutils"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestProductsRepository_GetAllProducts(t *testing.T) {
	db := testutils.SetupSQLite(t)
	repo := repository.NewProductsRepository(db)

	category := models.Category{
		Code: "SHOES",
		Name: "Shoes",
	}
	err := db.Create(&category).Error
	assert.NoError(t, err)

	product := models.Product{
		Code:       "PROD001",
		Price:      decimal.NewFromFloat(199.99),
		CategoryId: category.ID,
		Variants: []models.Variant{
			{Name: "Variant 99", SKU: "ABC123", Price: decimal.NewFromFloat(198.99)},
		},
	}

	err = db.Create(&product).Error
	assert.NoError(t, err)

	products, err := repo.GetAllProducts()

	assert.NoError(t, err)
	assert.Len(t, products, 1)

	p := products[0]

	assert.Equal(t, "PROD001", p.Code)
	assert.Equal(t, category.ID, p.CategoryId)
	assert.Equal(t, "Shoes", p.Category.Name)

	assert.Len(t, p.Variants, 1)
	assert.Equal(t, "Variant 99", p.Variants[0].Name)

	assert.Greater(t, p.ID, uint(0))
}
