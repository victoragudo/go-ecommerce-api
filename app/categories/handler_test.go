package categories

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/victoragudo/go-ecommerce-api/models"
)

type MockCategoriesRepository struct {
	GetAllCategoriesResult []models.Category
	GetAllCategoriesError  error
	CreateCategoryError    error

	LastCreatedCategory *models.Category
}

func (m *MockCategoriesRepository) GetAllCategories(ctx context.Context) ([]models.Category, error) {
	return m.GetAllCategoriesResult, m.GetAllCategoriesError
}

func (m *MockCategoriesRepository) CreateCategory(ctx context.Context, category *models.Category) error {
	m.LastCreatedCategory = category
	return m.CreateCategoryError
}

func TestHandleGet(t *testing.T) {
	t.Run("successful response with categories", func(t *testing.T) {
		expectedCategories := []models.Category{
			{Code: "CLOTHING", Name: "Clothing"},
			{Code: "SHOES", Name: "Shoes"},
			{Code: "ACCESSORIES", Name: "Accessories"},
		}

		mockRepo := &MockCategoriesRepository{
			GetAllCategoriesResult: expectedCategories,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/categories", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response.Categories, 3)
		assert.Equal(t, "CLOTHING", response.Categories[0].Code)
		assert.Equal(t, "Clothing", response.Categories[0].Name)
		assert.Equal(t, "SHOES", response.Categories[1].Code)
		assert.Equal(t, "Shoes", response.Categories[1].Name)
		assert.Equal(t, "ACCESSORIES", response.Categories[2].Code)
		assert.Equal(t, "Accessories", response.Categories[2].Name)
	})

	t.Run("empty categories list", func(t *testing.T) {
		mockRepo := &MockCategoriesRepository{
			GetAllCategoriesResult: []models.Category{},
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/categories", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

		var response Response
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response.Categories, 0)
	})

	t.Run("database error", func(t *testing.T) {
		mockRepo := &MockCategoriesRepository{
			GetAllCategoriesError: assert.AnError,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("GET", "/categories", nil)
		w := httptest.NewRecorder()

		handler.HandleGet(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestHandlePost(t *testing.T) {
	t.Run("successful category creation", func(t *testing.T) {
		requestBody := CreateCategoryRequest{
			Code: "ELECTRONICS",
			Name: "Electronics",
		}
		body, _ := json.Marshal(requestBody)

		mockRepo := &MockCategoriesRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.NotNil(t, mockRepo.LastCreatedCategory)
		assert.Equal(t, "ELECTRONICS", mockRepo.LastCreatedCategory.Code)
		assert.Equal(t, "Electronics", mockRepo.LastCreatedCategory.Name)

		var response CategoryResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "ELECTRONICS", response.Code)
		assert.Equal(t, "Electronics", response.Name)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		invalidJSON := "invalid json"

		mockRepo := &MockCategoriesRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", strings.NewReader(invalidJSON))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, mockRepo.LastCreatedCategory)
	})

	t.Run("missing code field", func(t *testing.T) {
		requestBody := CreateCategoryRequest{
			Name: "Electronics",
		}
		body, _ := json.Marshal(requestBody)

		mockRepo := &MockCategoriesRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, mockRepo.LastCreatedCategory)
	})

	t.Run("missing name field", func(t *testing.T) {
		requestBody := CreateCategoryRequest{
			Code: "ELECTRONICS",
		}
		body, _ := json.Marshal(requestBody)

		mockRepo := &MockCategoriesRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, mockRepo.LastCreatedCategory)
	})

	t.Run("empty fields", func(t *testing.T) {
		requestBody := CreateCategoryRequest{
			Code: "",
			Name: "",
		}
		body, _ := json.Marshal(requestBody)

		mockRepo := &MockCategoriesRepository{}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Nil(t, mockRepo.LastCreatedCategory)
	})

	t.Run("database error", func(t *testing.T) {
		requestBody := CreateCategoryRequest{
			Code: "ELECTRONICS",
			Name: "Electronics",
		}
		body, _ := json.Marshal(requestBody)

		mockRepo := &MockCategoriesRepository{
			CreateCategoryError: assert.AnError,
		}
		handler := &Handler{repo: mockRepo}

		req := httptest.NewRequest("POST", "/categories", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.HandlePost(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.NotNil(t, mockRepo.LastCreatedCategory)
		assert.Equal(t, "ELECTRONICS", mockRepo.LastCreatedCategory.Code)
		assert.Equal(t, "Electronics", mockRepo.LastCreatedCategory.Name)
	})
}
