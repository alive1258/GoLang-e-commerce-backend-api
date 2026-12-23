package categories

import (
	"context"
	"errors"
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

func (r *Repository) Create(ctx context.Context, c *Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *Repository) FindAll(ctx context.Context) ([]Category, error) {
	var cs []Category
	err := r.db.WithContext(ctx).Order("name asc").Find(&cs).Error
	return cs, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Category, error) {
	var c Category
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrCategoryNotFound
	}
	return &c, err
}

func (r *Repository) FindBySlug(ctx context.Context, slug string) (*Category, error) {
	var c Category
	err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrCategoryNotFound
	}
	return &c, err
}

func (r *Repository) Update(ctx context.Context, id string, fields map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&Category{}).Where("id = ?", id).Updates(fields).Error
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&Category{}, "id = ?", id).Error
}

// Cache helpers.
const cacheKeyAll = "categories:all"

func (r *Repository) GetCachedAll(ctx context.Context) (string, error) {
	return r.rdb.Get(ctx, cacheKeyAll).Result()
}

func (r *Repository) SetCachedAll(ctx context.Context, payload string) error {
	return r.rdb.Set(ctx, cacheKeyAll, payload, 30*time.Minute).Err()
}

func (r *Repository) InvalidateCache(ctx context.Context) {
	_ = r.rdb.Del(ctx, cacheKeyAll).Err()
}