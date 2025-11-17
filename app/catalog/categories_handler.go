package catalog

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/mytheresa/go-hiring-challenge/repository"
)

type CategoriesHandler struct {
	repo repository.CategoriesRepo
}

func NewCategoriesHandler(repo repository.CategoriesRepo) *CategoriesHandler {
	return &CategoriesHandler{
		repo: repo,
	}
}

type CategoryResponse struct {
	ID   uint   `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type CategoriesListResponse struct {
	Categories []CategoryResponse `json:"categories"`
}

// HandleGetAll returns all categories
func (h *CategoriesHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetAllCategories()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch categories")
		return
	}

	responses := make([]CategoryResponse, len(categories))
	for i, cat := range categories {
		responses[i] = CategoryResponse{
			ID:   cat.ID,
			Code: cat.Code,
			Name: cat.Name,
		}
	}

	api.OKResponse(w, CategoriesListResponse{Categories: responses})
}

// HandleCreate creates a new category
func (h *CategoriesHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		api.ErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req models.Category
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)

	if req.Code == "" || req.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "code and name are required")
		return
	}

	category, err := h.repo.CreateCategory(&req)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			api.ErrorResponse(w, http.StatusConflict, "category code already exists")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	api.OKResponse(w, CategoryResponse{
		ID:   category.ID,
		Code: category.Code,
		Name: category.Name,
	})
}
