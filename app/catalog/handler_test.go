package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/victoragudo/go-ecommerce-api/models"
	apperrors "github.com/victoragudo/go-ecommerce-api/pkg/errors"
)

func NewNotFoundError(msg string) error {
	return apperrors.NewNotFoundError(msg)
}

func NewDatabaseError(msg string, err error) error {
	return apperrors.NewDatabaseError(msg, err)
}

type MockProductsRepository struct {
	GetProductsResult      []models.Product
	GetProductsError       error
	CountProductsResult    int64
	CountProductsError     error
	GetProductByCodeResult *models.Product
	GetProductByCodeError  error
	GetAllProductsResult   []models.Product
	GetAllProductsError    error

	LastFilter models.ProductFilter
	LastCode   string
}

func (m *MockProductsRepository) GetProducts(ctx context.Context, filter models.ProductFilter) ([]models.Product, error) {
	m.LastFilter = filter
	return m.GetProductsResult, m.GetProductsError
}

func (m *MockProductsRepository) CountProducts(ctx context.Context, filter models.ProductFilter) (int64, error) {
	m.LastFilter = filter
	return m.CountProductsResult, m.CountProductsError
}

func (m *MockProductsRepository) GetProductByCode(ctx context.Context, code string) (*models.Product, error) {
	m.LastCode = code
	return m.GetProductByCodeResult, m.GetProductByCodeError
}

func (m *MockProductsRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return m.GetAllProductsResult, m.GetAllProductsError
}

func (m *MockProductsRepository) GetProductsWithCount(ctx context.Context, filter models.ProductFilter) ([]models.Product, int64, error) {
	m.LastFilter = filter
	if m.CountProductsError != nil {
		return nil, 0, m.CountProductsError
	}
	return m.GetProductsResult, m.CountProductsResult, m.GetProductsError
}

func TestHandleGet(t *testing.T) {
	t.Run("default pagination", func(t *testing.T) {
		expectedProducts := []models.Product{
			{
				Code:  "PROD001",
				Price: decimal.NewFromFloat(10.99),
				Category: models.Category{
					Code: "CLOTHING",
					Name: "Clothing",
				},
			},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 1,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.Equal(t, 0, mockRepo.LastFilter.Offset)
		assert.Equal(t, 10, mockRepo.LastFilter.Limit)

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Len(t, response.Products, 1)
		assert.Equal(t, "PROD001", response.Products[0].Code)
		assert.Equal(t, 10.99, response.Products[0].Price)
		assert.Equal(t, "CLOTHING", response.Products[0].Category.Code)
		assert.Equal(t, "Clothing", response.Products[0].Category.Name)
	})

	t.Run("custom pagination", func(t *testing.T) {
		expectedProducts := []models.Product{
			{Code: "PROD002", Price: decimal.NewFromFloat(12.49), Category: models.Category{Code: "SHOES", Name: "Shoes"}},
			{Code: "PROD003", Price: decimal.NewFromFloat(8.75), Category: models.Category{Code: "ACCESSORIES", Name: "Accessories"}},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 3,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog?offset=1&limit=2", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, 1, mockRepo.LastFilter.Offset)
		assert.Equal(t, 2, mockRepo.LastFilter.Limit)

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(3), response.Total)
		assert.Len(t, response.Products, 2)
		assert.Equal(t, "PROD002", response.Products[0].Code)
		assert.Equal(t, "PROD003", response.Products[1].Code)
	})

	t.Run("limit validation", func(t *testing.T) {
		expectedProducts := []models.Product{
			{Code: "PROD001", Price: decimal.NewFromFloat(10.99), Category: models.Category{Code: "CLOTHING", Name: "Clothing"}},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 1,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog?limit=200", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, 10, mockRepo.LastFilter.Limit)

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response.Products, 1)
	})

	t.Run("category filter", func(t *testing.T) {
		expectedProducts := []models.Product{
			{Code: "PROD001", Price: decimal.NewFromFloat(10.99), Category: models.Category{Code: "CLOTHING", Name: "Clothing"}},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 1,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog?category=CLOTHING", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "CLOTHING", mockRepo.LastFilter.CategoryCode)

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Len(t, response.Products, 1)
		assert.Equal(t, "PROD001", response.Products[0].Code)
		assert.Equal(t, "CLOTHING", response.Products[0].Category.Code)
	})

	t.Run("price filter", func(t *testing.T) {
		expectedProducts := []models.Product{
			{Code: "PROD001", Price: decimal.NewFromFloat(10.99), Category: models.Category{Code: "CLOTHING", Name: "Clothing"}},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 1,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog?price_less_than=12.0", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.NotNil(t, mockRepo.LastFilter.PriceLessThan)
		assert.Equal(t, "12", mockRepo.LastFilter.PriceLessThan.String())

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Len(t, response.Products, 1)
		assert.Equal(t, "PROD001", response.Products[0].Code)
	})

	t.Run("combined filters", func(t *testing.T) {
		expectedProducts := []models.Product{
			{Code: "PROD001", Price: decimal.NewFromFloat(10.99), Category: models.Category{Code: "CLOTHING", Name: "Clothing"}},
		}

		mockRepo := &MockProductsRepository{
			GetProductsResult:   expectedProducts,
			CountProductsResult: 1,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog?category=CLOTHING&price_less_than=20.0&offset=0&limit=5", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "CLOTHING", mockRepo.LastFilter.CategoryCode)
		assert.NotNil(t, mockRepo.LastFilter.PriceLessThan)
		assert.Equal(t, 0, mockRepo.LastFilter.Offset)
		assert.Equal(t, 5, mockRepo.LastFilter.Limit)

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, int64(1), response.Total)
		assert.Len(t, response.Products, 1)
		assert.Equal(t, "PROD001", response.Products[0].Code)
	})

	t.Run("database error on GetProducts", func(t *testing.T) {
		mockRepo := &MockProductsRepository{
			GetProductsError: assert.AnError,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("database error on CountProducts", func(t *testing.T) {
		mockRepo := &MockProductsRepository{
			GetProductsResult:  []models.Product{},
			CountProductsError: assert.AnError,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestHandleGetByCode(t *testing.T) {
	t.Run("product found with variants", func(t *testing.T) {
		product := &models.Product{
			Code:  "PROD001",
			Price: decimal.NewFromFloat(10.99),
			Category: models.Category{
				Code: "CLOTHING",
				Name: "Clothing",
			},
			Variants: []models.Variant{
				{
					Name:  "Variant A",
					SKU:   "SKU001A",
					Price: decimal.NewFromFloat(11.99),
				},
				{
					Name:  "Variant B",
					SKU:   "SKU001B",
					Price: decimal.NewFromFloat(0),
				},
			},
		}

		mockRepo := &MockProductsRepository{
			GetProductByCodeResult: product,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		w := httptest.NewRecorder()

		handler.HandleGetByCode(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.Equal(t, "PROD001", mockRepo.LastCode)

		var response ProductDetailResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "PROD001", response.Code)
		assert.Equal(t, 10.99, response.Price)
		assert.Equal(t, "CLOTHING", response.Category.Code)
		assert.Equal(t, "Clothing", response.Category.Name)
		assert.Len(t, response.Variants, 2)
		assert.Equal(t, "Variant A", response.Variants[0].Name)
		assert.Equal(t, 11.99, response.Variants[0].Price)
		assert.Equal(t, "Variant B", response.Variants[1].Name)
		assert.Equal(t, 10.99, response.Variants[1].Price)
	})

	t.Run("product not found", func(t *testing.T) {
		mockRepo := &MockProductsRepository{
			GetProductByCodeError: NewNotFoundError("product not found"),
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog/NONEXISTENT", nil)
		req.SetPathValue("code", "NONEXISTENT")
		w := httptest.NewRecorder()

		handler.HandleGetByCode(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "NONEXISTENT", mockRepo.LastCode)
	})

	t.Run("empty code", func(t *testing.T) {
		mockRepo := &MockProductsRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog/", nil)
		req.SetPathValue("code", "")
		w := httptest.NewRecorder()

		handler.HandleGetByCode(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("database error", func(t *testing.T) {
		mockRepo := &MockProductsRepository{
			GetProductByCodeError: NewDatabaseError("database error", assert.AnError),
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
		req.SetPathValue("code", "PROD001")
		w := httptest.NewRecorder()

		handler.HandleGetByCode(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "PROD001", mockRepo.LastCode)
	})
}
