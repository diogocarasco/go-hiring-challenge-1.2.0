package catalog

import (
	"net/http"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductDetailsHandler struct {
	repo repository.ProductsRepo
}

func NewProductDetailsHandler(repo repository.ProductsRepo) *ProductDetailsHandler {
	return &ProductDetailsHandler{
		repo: repo,
	}
}

type ProductDetailsResponse struct {
	Code     string            `json:"code"`
	Price    float64           `json:"price"`
	Category CategoryResponse  `json:"category"`
	Variants []VariantResponse `json:"variants"`
}

type VariantResponse struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

// HandleGetByCode returns product details by product code
func (h *ProductDetailsHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/catalog/"), "/")
	if len(pathParts) == 0 || pathParts[0] == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
		return
	}

	code := pathParts[0]

	product, err := h.repo.GetProductByCode(code)
	if err != nil {
		if err.Error() == "product not found" || err == gorm.ErrRecordNotFound {
			api.ErrorResponse(w, http.StatusNotFound, "product not found")
			return
		}
		api.ErrorResponse(w, http.StatusInternalServerError, "failed to fetch product")
		return
	}

	variants := make([]VariantResponse, len(product.Variants))
	for i, v := range product.Variants {
		variantPrice := product.Price
		if v.Price != (decimal.Decimal{}) {
			variantPrice = v.Price
		}

		variants[i] = VariantResponse{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: variantPrice.InexactFloat64(),
		}
	}

	response := ProductDetailsResponse{
		Code:  product.Code,
		Price: product.Price.InexactFloat64(),
		Category: CategoryResponse{
			ID:   product.Category.ID,
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	}

	api.OKResponse(w, response)
}
