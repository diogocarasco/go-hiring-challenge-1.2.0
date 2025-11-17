package catalog

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
)

// mockCategoriesRepository implements repository.CategoriesRepository for testing
type mockCategoriesRepository struct {
	categories []models.Category
	err        error
	createErr  error
}

func (m *mockCategoriesRepository) GetAllCategories() ([]models.Category, error) {
	return m.categories, m.err
}

func (m *mockCategoriesRepository) CreateCategory(cat *models.Category) (*models.Category, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	cat.ID = uint(len(m.categories) + 1)
	m.categories = append(m.categories, *cat)
	return cat, nil
}

func (m *mockCategoriesRepository) GetCategoryByCode(code string) (*models.Category, error) {
	for i := range m.categories {
		if m.categories[i].Code == code {
			return &m.categories[i], nil
		}
	}
	return nil, nil
}

func setupTestCategories() []models.Category {
	return []models.Category{
		{ID: 1, Code: "CLOTHING", Name: "Clothing"},
		{ID: 2, Code: "SHOES", Name: "Shoes"},
		{ID: 3, Code: "ACCESSORIES", Name: "Accessories"},
	}
}

func TestCategoriesHandler_GetAll_Success(t *testing.T) {
	categories := setupTestCategories()
	mock := &mockCategoriesRepository{categories: categories}
	handler := NewCategoriesHandler(mock)

	req := httptest.NewRequest("GET", "/categories", nil)
	rw := httptest.NewRecorder()

	handler.HandleGetAll(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp CategoriesListResponse
	if err := json.NewDecoder(rw.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Categories) != 3 {
		t.Errorf("expected 3 categories, got %d", len(resp.Categories))
	}

	if resp.Categories[0].Code != "CLOTHING" {
		t.Errorf("expected first category code CLOTHING, got %s", resp.Categories[0].Code)
	}
}

func TestCategoriesHandler_Create_Success(t *testing.T) {
	mock := &mockCategoriesRepository{categories: []models.Category{}}
	handler := NewCategoriesHandler(mock)

	req := httptest.NewRequest("POST", "/categories", strings.NewReader(`{"code":"HATS","name":"Hats"}`))
	rw := httptest.NewRecorder()

	handler.HandleCreate(rw, req)

	if rw.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rw.Code)
	}

	var resp CategoryResponse
	if err := json.NewDecoder(rw.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Code != "HATS" {
		t.Errorf("expected category code HATS, got %s", resp.Code)
	}

	if resp.Name != "Hats" {
		t.Errorf("expected category name Hats, got %s", resp.Name)
	}
}

func TestCategoriesHandler_Create_InvalidRequest(t *testing.T) {
	mock := &mockCategoriesRepository{}
	handler := NewCategoriesHandler(mock)

	body := bytes.NewBufferString(`invalid json`)
	req := httptest.NewRequest("POST", "/categories", body)
	rw := httptest.NewRecorder()

	handler.HandleCreate(rw, req)

	if rw.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rw.Code)
	}
}

func TestCategoriesHandler_Create_MissingFields(t *testing.T) {
	mock := &mockCategoriesRepository{}
	handler := NewCategoriesHandler(mock)

	body := bytes.NewBufferString(`{"code":"HATS"}`)
	req := httptest.NewRequest("POST", "/categories", body)
	rw := httptest.NewRecorder()

	handler.HandleCreate(rw, req)

	if rw.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rw.Code)
	}
}
