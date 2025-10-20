package models

import (
	"context"

	"github.com/shopspring/decimal"
	apperrors "github.com/victoragudo/go-ecommerce-api/pkg/errors"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

type ProductFilter struct {
	CategoryCode  string
	PriceLessThan *decimal.Decimal
	Offset        int
	Limit         int
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) GetAllProducts(ctx context.Context) ([]Product, error) {
	var products []Product
	if err := r.db.WithContext(ctx).Preload("Variants").Preload("Category").Find(&products).Error; err != nil {
		return nil, apperrors.NewDatabaseError("failed to fetch all products", err)
	}
	return products, nil
}

func (r *ProductsRepository) GetProducts(ctx context.Context, filter ProductFilter) ([]Product, error) {
	var products []Product
	query := r.db.WithContext(ctx).Preload("Category")

	if filter.CategoryCode != "" {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", filter.CategoryCode)
	}

	if filter.PriceLessThan != nil {
		query = query.Where("products.price < ?", *filter.PriceLessThan)
	}

	if err := query.Offset(filter.Offset).Limit(filter.Limit).Find(&products).Error; err != nil {
		return nil, apperrors.NewDatabaseError("failed to fetch products", err)
	}
	return products, nil
}

func (r *ProductsRepository) GetProductsWithCount(ctx context.Context, filter ProductFilter) ([]Product, int64, error) {
	var products []Product
	var count int64

	baseQuery := r.db.WithContext(ctx).Model(&Product{})

	if filter.CategoryCode != "" {
		baseQuery = baseQuery.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", filter.CategoryCode)
	}

	if filter.PriceLessThan != nil {
		baseQuery = baseQuery.Where("products.price < ?", *filter.PriceLessThan)
	}

	if err := baseQuery.Count(&count).Error; err != nil {
		return nil, 0, apperrors.NewDatabaseError("failed to count products", err)
	}

	query := r.db.WithContext(ctx).Preload("Category")

	if filter.CategoryCode != "" {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", filter.CategoryCode)
	}

	if filter.PriceLessThan != nil {
		query = query.Where("products.price < ?", *filter.PriceLessThan)
	}

	if err := query.Offset(filter.Offset).Limit(filter.Limit).Find(&products).Error; err != nil {
		return nil, 0, apperrors.NewDatabaseError("failed to fetch products", err)
	}

	return products, count, nil
}

func (r *ProductsRepository) CountProducts(ctx context.Context, filter ProductFilter) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&Product{})

	if filter.CategoryCode != "" {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").
			Where("categories.code = ?", filter.CategoryCode)
	}

	if filter.PriceLessThan != nil {
		query = query.Where("products.price < ?", *filter.PriceLessThan)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, apperrors.NewDatabaseError("failed to count products", err)
	}
	return count, nil
}

func (r *ProductsRepository) GetProductByCode(ctx context.Context, code string) (*Product, error) {
	var product Product
	if err := r.db.WithContext(ctx).Preload("Variants").Preload("Category").Where("code = ?", code).First(&product).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NewNotFoundError("product not found")
		}
		return nil, apperrors.NewDatabaseError("failed to fetch product", err)
	}
	return &product, nil
}
