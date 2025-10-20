package catalog

import (
	"context"
	"net/http"
	"strconv"

	"github.com/shopspring/decimal"
	"github.com/victoragudo/go-ecommerce-api/app/api"
	"github.com/victoragudo/go-ecommerce-api/models"
	apperrors "github.com/victoragudo/go-ecommerce-api/pkg/errors"
)

type ProductsRepositoryInterface interface {
	GetProducts(ctx context.Context, filter models.ProductFilter) ([]models.Product, error)
	CountProducts(ctx context.Context, filter models.ProductFilter) (int64, error)
	GetProductsWithCount(ctx context.Context, filter models.ProductFilter) ([]models.Product, int64, error)
	GetProductByCode(ctx context.Context, code string) (*models.Product, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
}

type Response struct {
	Products []Product `json:"products"`
	Total    int64     `json:"total"`
}

type Product struct {
	Code     string   `json:"code"`
	Price    float64  `json:"price"`
	Category Category `json:"category"`
}

type Category struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Handler struct {
	repo ProductsRepositoryInterface
}

func NewCatalogHandler(r ProductsRepositoryInterface) *Handler {
	return &Handler{
		repo: r,
	}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	filter := models.ProductFilter{
		Offset: 0,
		Limit:  10,
	}

	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit >= 1 && limit <= 100 {
			filter.Limit = limit
		}
	}

	if category := r.URL.Query().Get("category"); category != "" {
		filter.CategoryCode = category
	}

	if priceLessThanStr := r.URL.Query().Get("price_less_than"); priceLessThanStr != "" {
		if priceLessThan, err := decimal.NewFromString(priceLessThanStr); err == nil {
			filter.PriceLessThan = &priceLessThan
		}
	}

	products, total, err := h.repo.GetProductsWithCount(r.Context(), filter)
	if err != nil {
		if apperrors.IsDatabase(err) {
			api.ErrorResponse(w, http.StatusInternalServerError, "failed to retrieve products")
		} else {
			api.ErrorResponse(w, http.StatusInternalServerError, "an unexpected error occurred")
		}
		return
	}

	responseProducts := make([]Product, 0, len(products))
	for _, p := range products {
		price := p.Price.InexactFloat64()
		responseProducts = append(responseProducts, Product{
			Code:  p.Code,
			Price: price,
			Category: Category{
				Code: p.Category.Code,
				Name: p.Category.Name,
			},
		})
	}

	response := Response{
		Products: responseProducts,
		Total:    total,
	}

	api.OKResponse(w, response)
}

type ProductDetailResponse struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category Category  `json:"category"`
	Variants []Variant `json:"variants"`
}

type Variant struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

func (h *Handler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Product code is required")
		return
	}

	product, err := h.repo.GetProductByCode(r.Context(), code)
	if err != nil {
		if apperrors.IsNotFound(err) {
			api.ErrorResponse(w, http.StatusNotFound, "Product not found")
		} else if apperrors.IsDatabase(err) {
			api.ErrorResponse(w, http.StatusInternalServerError, "failed to retrieve product")
		} else {
			api.ErrorResponse(w, http.StatusInternalServerError, "an unexpected error occurred")
		}
		return
	}

	variants := make([]Variant, 0, len(product.Variants))
	for _, v := range product.Variants {
		variantPrice := v.Price.InexactFloat64()
		if v.Price.IsZero() {
			variantPrice = product.Price.InexactFloat64()
		}
		variants = append(variants, Variant{
			Name:  v.Name,
			SKU:   v.SKU,
			Price: variantPrice,
		})
	}

	productPrice := product.Price.InexactFloat64()

	response := ProductDetailResponse{
		Code:  product.Code,
		Price: productPrice,
		Category: Category{
			Code: product.Category.Code,
			Name: product.Category.Name,
		},
		Variants: variants,
	}

	api.OKResponse(w, response)
}
