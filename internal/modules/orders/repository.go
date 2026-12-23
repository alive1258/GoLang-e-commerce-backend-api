package orders

import (
	"context"
	"errors"

	"gorm.io/gorm"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTx(ctx context.Context, tx *gorm.DB, o *Order) error {
	return tx.WithContext(ctx).Create(o).Error
}

func (r *Repository) CreateItemsTx(ctx context.Context, tx *gorm.DB, items []OrderItem) error {
	return tx.WithContext(ctx).Create(&items).Error
}

func (r *Repository) FindByIdempotencyKeyTx(ctx context.Context, tx *gorm.DB, key string) (*Order, error) {
	var o Order
	err := tx.WithContext(ctx).Where("idempotency_key = ?", key).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &o, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Order, error) {
	var o Order
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&o).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	return &o, err
}

func (r *Repository) Items(ctx context.Context, orderID string) ([]OrderItem, error) {
	var items []OrderItem
	err := r.db.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error
	return items, err
}

func (r *Repository) ListByUser(ctx context.Context, userID string) ([]Order, error) {
	var os []Order
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at desc").Find(&os).Error
	return os, err
}