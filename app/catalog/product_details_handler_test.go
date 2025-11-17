package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

func TestProductDetailsHandler_GetByCode_Success(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products}
	handler := NewProductDetailsHandler(mock)

	req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
	rw := httptest.NewRecorder()

	handler.HandleGetByCode(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp ProductDetailsResponse
	if err := json.NewDecoder(rw.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Code != "PROD001" {
		t.Errorf("expected product code PROD001, got %s", resp.Code)
	}

	if resp.Category.Code != "CLOTHING" {
		t.Errorf("expected category CLOTHING, got %s", resp.Category.Code)
	}

	if len(resp.Variants) != 1 {
		t.Errorf("expected 1 variant, got %d", len(resp.Variants))
	}
}

func TestProductDetailsHandler_GetByCode_NotFound(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products}
	handler := NewProductDetailsHandler(mock)

	req := httptest.NewRequest("GET", "/catalog/NONEXISTENT", nil)
	rw := httptest.NewRecorder()

	handler.HandleGetByCode(rw, req)

	if rw.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rw.Code)
	}
}

func TestProductDetailsHandler_VariantPriceInheritance(t *testing.T) {
	category := models.Category{ID: 1, Code: "TEST", Name: "Test"}
	product := models.Product{
		ID:       1,
		Code:     "TEST001",
		Price:    decimal.NewFromFloat(20.0),
		Category: category,
		Variants: []models.Variant{
			{ID: 1, ProductID: 1, Name: "V1", SKU: "SKU1", Price: decimal.NewFromFloat(25.0)}, // Has own price
			{ID: 2, ProductID: 1, Name: "V2", SKU: "SKU2", Price: decimal.Decimal{}},          // No price, should inherit
		},
	}

	mock := &mockProductsRepository{products: []models.Product{product}}
	handler := NewProductDetailsHandler(mock)

	req := httptest.NewRequest("GET", "/catalog/TEST001", nil)
	rw := httptest.NewRecorder()

	handler.HandleGetByCode(rw, req)

	var resp ProductDetailsResponse
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Variants) != 2 {
		t.Errorf("expected 2 variants, got %d", len(resp.Variants))
	}

	if resp.Variants[0].Price != 25.0 {
		t.Errorf("expected variant 1 price 25.0, got %.2f", resp.Variants[0].Price)
	}

	if resp.Variants[1].Price != 20.0 {
		t.Errorf("expected variant 2 to inherit product price 20.0, got %.2f", resp.Variants[1].Price)
	}
}

func TestProductDetailsHandler_NoVariants(t *testing.T) {
	category := models.Category{ID: 1, Code: "TEST", Name: "Test"}
	product := models.Product{
		ID:       1,
		Code:     "TEST001",
		Price:    decimal.NewFromFloat(20.0),
		Category: category,
		Variants: []models.Variant{},
	}

	mock := &mockProductsRepository{products: []models.Product{product}}
	handler := NewProductDetailsHandler(mock)

	req := httptest.NewRequest("GET", "/catalog/TEST001", nil)
	rw := httptest.NewRecorder()

	handler.HandleGetByCode(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp ProductDetailsResponse
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Variants) != 0 {
		t.Errorf("expected 0 variants, got %d", len(resp.Variants))
	}
}
