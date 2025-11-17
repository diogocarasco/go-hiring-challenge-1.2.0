package catalog

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

// mockProductsRepository implements repository.ProductsRepo for testing
type mockProductsRepository struct {
	products []models.Product
	total    int64
	err      error
}

func (m *mockProductsRepository) GetAllProducts() ([]models.Product, error) {
	return m.products, m.err
}

func (m *mockProductsRepository) GetProductsByFilters(offset, limit int, categoryCode string, priceLessThan *float64) ([]models.Product, int64, error) {
	if m.err != nil {
		return nil, 0, m.err
	}

	filtered := m.products

	if categoryCode != "" {
		var filtered2 []models.Product
		for _, p := range filtered {
			if p.Category.Code == categoryCode {
				filtered2 = append(filtered2, p)
			}
		}
		filtered = filtered2
	}

	if priceLessThan != nil {
		var filtered2 []models.Product
		for _, p := range filtered {
			if p.Price.InexactFloat64() < *priceLessThan {
				filtered2 = append(filtered2, p)
			}
		}
		filtered = filtered2
	}

	if offset >= len(filtered) {
		return []models.Product{}, int64(len(m.products)), nil
	}

	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[offset:end], int64(len(m.products)), nil
}

func (m *mockProductsRepository) GetProductByCode(code string) (*models.Product, error) {
	for i := range m.products {
		if m.products[i].Code == code {
			return &m.products[i], nil
		}
	}
	return nil, fmt.Errorf("product not found")
}

func setupTestProducts() []models.Product {
	clothingCat := models.Category{ID: 1, Code: "CLOTHING", Name: "Clothing"}
	shoesCat := models.Category{ID: 2, Code: "SHOES", Name: "Shoes"}

	return []models.Product{
		{
			ID:       1,
			Code:     "PROD001",
			Price:    decimal.NewFromFloat(10.99),
			Category: clothingCat,
			Variants: []models.Variant{
				{ID: 1, ProductID: 1, Name: "Variant A", SKU: "SKU001A", Price: decimal.NewFromFloat(11.99)},
			},
		},
		{
			ID:       2,
			Code:     "PROD002",
			Price:    decimal.NewFromFloat(12.49),
			Category: shoesCat,
			Variants: []models.Variant{},
		},
		{
			ID:       3,
			Code:     "PROD003",
			Price:    decimal.NewFromFloat(5.50),
			Category: shoesCat,
			Variants: []models.Variant{},
		},
	}
}

func TestHandleGet_Success(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products, total: int64(len(products))}
	handler := NewCatalogHandler(mock)

	req := httptest.NewRequest("GET", "/catalog", nil)
	rw := httptest.NewRecorder()

	handler.HandleGet(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp Response
	if err := json.NewDecoder(rw.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Products) != 3 {
		t.Errorf("expected 3 products, got %d", len(resp.Products))
	}

	if resp.Total != 3 {
		t.Errorf("expected total 3, got %d", resp.Total)
	}

	if resp.Products[0].Code != "PROD001" {
		t.Errorf("expected first product code PROD001, got %s", resp.Products[0].Code)
	}

	if resp.Products[0].Category.Code != "CLOTHING" {
		t.Errorf("expected category CLOTHING, got %s", resp.Products[0].Category.Code)
	}
}

func TestHandleGet_WithPagination(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products, total: int64(len(products))}
	handler := NewCatalogHandler(mock)

	req := httptest.NewRequest("GET", "/catalog?offset=0&limit=2", nil)
	rw := httptest.NewRecorder()

	handler.HandleGet(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp Response
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Products) != 2 {
		t.Errorf("expected 2 products with limit=2, got %d", len(resp.Products))
	}

	if resp.Total != 3 {
		t.Errorf("expected total 3, got %d", resp.Total)
	}
}

func TestHandleGet_InvalidLimit(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products, total: int64(len(products))}
	handler := NewCatalogHandler(mock)

	req := httptest.NewRequest("GET", "/catalog?limit=150", nil)
	rw := httptest.NewRecorder()

	handler.HandleGet(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp Response
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Products) > 3 {
		t.Errorf("expected max 3 products, got %d", len(resp.Products))
	}
}

func TestHandleGet_InvalidOffset(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products, total: int64(len(products))}
	handler := NewCatalogHandler(mock)

	req := httptest.NewRequest("GET", "/catalog?offset=100", nil)
	rw := httptest.NewRecorder()

	handler.HandleGet(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp Response
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Products) != 0 {
		t.Errorf("expected 0 products with offset=100, got %d", len(resp.Products))
	}
}

func TestHandleGet_DefaultPaginationValues(t *testing.T) {
	products := setupTestProducts()
	mock := &mockProductsRepository{products: products, total: int64(len(products))}
	handler := NewCatalogHandler(mock)

	req := httptest.NewRequest("GET", "/catalog", nil)
	rw := httptest.NewRecorder()

	handler.HandleGet(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp Response
	json.NewDecoder(rw.Body).Decode(&resp)

	if len(resp.Products) != 3 {
		t.Errorf("expected 3 products with default pagination, got %d", len(resp.Products))
	}
}
