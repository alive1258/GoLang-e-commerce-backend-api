package inventory

import (
	"context"

	"gorm.io/gorm"
)

type Service struct {
	repo *Repository
	db   *gorm.DB
}

func NewService(repo *Repository, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) Get(ctx context.Context, variantID string) (*InventoryDTO, error) {
	inv, err := s.repo.Get(ctx, variantID)
	if err != nil {
		return nil, err
	}
	return toDTO(inv), nil
}

func (s *Service) Adjust(ctx context.Context, req AdjustmentRequest) (*InventoryDTO, error) {
	inv, err := s.repo.Adjust(ctx, req.VariantID, req.Delta, req.Reason)
	if err != nil {
		return nil, err
	}
	return toDTO(inv), nil
}

func (s *Service) Movements(ctx context.Context, variantID string) ([]InventoryMovement, error) {
	return s.repo.Movements(ctx, variantID)
}

func (s *Service) ReserveTx(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	return s.repo.Reserve(ctx, tx, variantID, quantity)
}

func (s *Service) ConfirmReservationTx(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	return s.repo.ConfirmReservation(ctx, tx, variantID, quantity)
}

func (s *Service) ReleaseReservationTx(ctx context.Context, tx *gorm.DB, variantID string, quantity int) error {
	return s.repo.ReleaseReservation(ctx, tx, variantID, quantity)
}

func toDTO(inv *Inventory) *InventoryDTO {
	return &InventoryDTO{
		VariantID:         inv.VariantID.String(),
		AvailableQuantity: inv.AvailableQuantity,
		ReservedQuantity:  inv.ReservedQuantity,
	}
}