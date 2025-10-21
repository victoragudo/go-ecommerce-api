package categories

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/victoragudo/go-ecommerce-api/app/api"
	"github.com/victoragudo/go-ecommerce-api/models"
	apperrors "github.com/victoragudo/go-ecommerce-api/pkg/errors"
)

type RepositoryInterface interface {
	GetAllCategories(ctx context.Context) ([]models.Category, error)
	CreateCategory(ctx context.Context, category *models.Category) error
}

type Response struct {
	Categories []CategoryResponse `json:"categories"`
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type CreateCategoryRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Handler struct {
	repo RepositoryInterface
}

func NewCategoriesHandler(r RepositoryInterface) *Handler {
	return &Handler{
		repo: r,
	}
}

func (h *Handler) HandleGet(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetAllCategories(r.Context())
	if err != nil {
		if apperrors.IsDatabase(err) {
			api.ErrorResponse(w, http.StatusInternalServerError, "failed to retrieve categories")
		} else {
			api.ErrorResponse(w, http.StatusInternalServerError, "an unexpected error occurred")
		}
		return
	}

	responseCategories := make([]CategoryResponse, 0, len(categories))
	for _, c := range categories {
		responseCategories = append(responseCategories, CategoryResponse{
			Code: c.Code,
			Name: c.Name,
		})
	}

	response := Response{
		Categories: responseCategories,
	}

	api.OKResponse(w, response)
}

func (h *Handler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var req CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	if req.Code == "" || req.Name == "" {
		api.ErrorResponse(w, http.StatusBadRequest, "Code and name are required")
		return
	}

	category := &models.Category{
		Code: req.Code,
		Name: req.Name,
	}

	if err := h.repo.CreateCategory(r.Context(), category); err != nil {
		if apperrors.IsAlreadyExists(err) {
			api.ErrorResponse(w, http.StatusConflict, "Category with this code already exists")
		} else if apperrors.IsDatabase(err) {
			api.ErrorResponse(w, http.StatusInternalServerError, "failed to create category")
		} else {
			api.ErrorResponse(w, http.StatusInternalServerError, "an unexpected error occurred")
		}
		return
	}

	response := CategoryResponse{
		Code: category.Code,
		Name: category.Name,
	}

	w.WriteHeader(http.StatusCreated)
	api.OKResponse(w, response)
}
