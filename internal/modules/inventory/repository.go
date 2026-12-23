package inventory

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Get(ctx context.Context, variantID string) (*Inventory, error) {
	var inv Inventory
	err := r.db.WithContext(ctx).Where("variant_id = ?", variantID).First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	return &inv, err
}

// Reserve reserves quantity for a variant inside an existing transaction.
// Returns ErrInsufficientStock when available < quantity.
func (r *Repository) Reserve(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	var inv Inventory
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("variant_id = ?", variantID).
		First(&inv).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperrors.ErrInsufficientStock
		}
		return err
	}
	if inv.AvailableQuantity < quantity {
		return apperrors.ErrInsufficientStock
	}
	return tx.WithContext(ctx).Model(&Inventory{}).
		Where("variant_id = ?", variantID).
		Updates(map[string]interface{}{
			"available_quantity": gorm.Expr("available_quantity - ?", quantity),
			"reserved_quantity":  gorm.Expr("reserved_quantity + ?", quantity),
		}).Error
}

func (r *Repository) ConfirmReservation(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	return tx.WithContext(ctx).Model(&Inventory{}).
		Where("variant_id = ?", variantID).
		Updates(map[string]interface{}{
			"reserved_quantity": gorm.Expr("GREATEST(reserved_quantity - ?, 0)", quantity),
		}).Error
}

func (r *Repository) ReleaseReservation(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	return tx.WithContext(ctx).Model(&Inventory{}).
		Where("variant_id = ?", variantID).
		Updates(map[string]interface{}{
			"reserved_quantity":  gorm.Expr("GREATEST(reserved_quantity - ?, 0)", quantity),
			"available_quantity": gorm.Expr("available_quantity + ?", quantity),
		}).Error
}

func (r *Repository) Adjust(ctx context.Context, variantID string, delta int, reason string) (*Inventory, error) {
	var inv Inventory
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("variant_id = ?", variantID).
			First(&inv).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				inv = Inventory{VariantID: mustUUID(variantID), AvailableQuantity: 0, ReservedQuantity: 0}
				if err := tx.Create(&inv).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		}
		if inv.AvailableQuantity+delta < 0 {
			return apperrors.ErrInsufficientStock
		}
		if err := tx.Model(&Inventory{}).
			Where("variant_id = ?", variantID).
			Update("available_quantity", inv.AvailableQuantity+delta).Error; err != nil {
			return err
		}
		movement := InventoryMovement{
			VariantID:    mustUUID(variantID),
			Quantity:     delta,
			MovementType: "adjustment",
			Reason:       reason,
		}
		return tx.Create(&movement).Error
	})
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (r *Repository) Movements(ctx context.Context, variantID string) ([]InventoryMovement, error) {
	var ms []InventoryMovement
	q := r.db.WithContext(ctx)
	if variantID != "" {
		q = q.Where("variant_id = ?", variantID)
	}
	err := q.Order("created_at desc").Limit(200).Find(&ms).Error
	return ms, err
}