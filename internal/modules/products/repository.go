package products

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
)

type Repository struct {
	db  *gorm.DB
	rdb *redis.Client
}

func NewRepository(db *gorm.DB, rdb *redis.Client) *Repository {
	return &Repository{db: db, rdb: rdb}
}

func (r *Repository) Create(ctx context.Context, p *Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Product, error) {
	var p Product
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrProductNotFound
	}
	return &p, err
}

func (r *Repository) FindBySlug(ctx context.Context, slug string) (*Product, error) {
	var p Product
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrProductNotFound
	}
	return &p, err
}

func (r *Repository) FindVariants(ctx context.Context, productID string) ([]ProductVariant, error) {
	var vs []ProductVariant
	err := r.db.WithContext(ctx).Where("product_id = ?", productID).Find(&vs).Error
	return vs, err
}

func (r *Repository) CreateVariant(ctx context.Context, v *ProductVariant) error {
	return r.db.WithContext(ctx).Create(v).Error
}

func (r *Repository) Update(ctx context.Context, id string, fields map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&Product{}).Where("id = ?", id).Updates(fields).Error
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Product{}, "id = ?", id).Error
}

func (r *Repository) FindWithFilter(ctx context.Context, f ProductFilter) ([]Product, int64, error) {
	allowedSort := map[string]string{
		"price":      "pv.price",
		"created_at": "products.created_at",
		"name":       "products.name",
	}
	sortCol := allowedSort[f.SortBy]
	if sortCol == "" {
		sortCol = "products.created_at"
	}
	order := "DESC"
	if f.SortOrder == "asc" {
		order = "ASC"
	}

	q := r.db.WithContext(ctx).Model(&Product{})

	if f.Search != "" {
		q = q.Where("products.name ILIKE ?", "%"+f.Search+"%")
	}
	if f.Category != "" {
		q = q.Where("products.category_id = ?", f.Category)
	}
	if f.Brand != "" {
		q = q.Where("products.brand_id = ?", f.Brand)
	}
	if f.Status != "" {
		q = q.Where("products.status = ?", f.Status)
	}
	if f.MinPrice != nil || f.MaxPrice != nil {
		q = q.Joins("LEFT JOIN product_variants pv ON pv.product_id = products.id")
		if f.MinPrice != nil {
			q = q.Where("pv.price >= ?", *f.MinPrice)
		}
		if f.MaxPrice != nil {
			q = q.Where("pv.price <= ?", *f.MaxPrice)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var items []Product
	err := q.Order(fmt.Sprintf("%s %s", sortCol, order)).
		Offset((f.Page - 1) * f.Limit).
		Limit(f.Limit).
		Find(&items).Error
	return items, total, err
}

// Cache helpers.
func cacheKey(id string) string { return "product:" + id }

func (r *Repository) GetCached(ctx context.Context, id string) (string, error) {
	return r.rdb.Get(ctx, cacheKey(id)).Result()
}

func (r *Repository) SetCached(ctx context.Context, id string, payload string) error {
	return r.rdb.Set(ctx, cacheKey(id), payload, 5*time.Minute).Err()
}

func (r *Repository) InvalidateCache(ctx context.Context, id string) {
	_ = r.rdb.Del(ctx, cacheKey(id)).Err()
	_ = json.Marshal // keep import if used elsewhere
}