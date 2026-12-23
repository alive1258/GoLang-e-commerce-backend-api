package orders

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/utils"
	"github.com/alive1258/commercecore/internal/database"
	"github.com/alive1258/commercecore/internal/modules/inventory"
	"github.com/alive1258/commercecore/internal/modules/products"
)

type ProductLookup interface {
	FindVariantByID(ctx context.Context, id string) (*products.ProductVariant, error)
	FindByID(ctx context.Context, id string) (*products.Product, error)
}

type simpleProductLookup struct {
	db *gorm.DB
}

func NewSimpleProductLookup(db *gorm.DB) ProductLookup {
	return &simpleProductLookup{db: db}
}

func (l *simpleProductLookup) FindVariantByID(ctx context.Context, id string) (*products.ProductVariant, error) {
	var v products.ProductVariant
	err := l.db.WithContext(ctx).Where("id = ?", id).First(&v).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrVariantNotFound
	}
	return &v, err
}

func (l *simpleProductLookup) FindByID(ctx context.Context, id string) (*products.Product, error) {
	var p products.Product
	err := l.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrProductNotFound
	}
	return &p, err
}

type Service struct {
	repo      *Repository
	db        *gorm.DB
	inv       *inventory.Service
	lookup    ProductLookup
}

func NewService(repo *Repository, db *gorm.DB, inv *inventory.Service) *Service {
	return &Service{
		repo:   repo,
		db:     db,
		inv:    inv,
		lookup: NewSimpleProductLookup(db),
	}
}

// Checkout creates an order and reserves inventory atomically.
func (s *Service) Checkout(ctx context.Context, userID string, req CheckoutRequest) (*OrderDTO, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return nil, apperrors.ErrInvalidInput
	}

	var created Order
	var createdItems []OrderItem

	err = database.WithTx(ctx, s.db, func(tx *gorm.DB) error {
		// Idempotency check.
		existing, err := s.repo.FindByIdempotencyKeyTx(ctx, tx, req.IdempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			created = *existing
			return nil
		}

		// Validate items, lock & reserve inventory.
		var total float64
		for _, it := range req.Items {
			variant, err := s.lookup.FindVariantByID(ctx, it.VariantID)
			if err != nil {
				return err
			}
			product, err := s.lookup.FindByID(ctx, variant.ProductID.String())
			if err != nil {
				return err
			}
			if product.Status != "active" {
				return apperrors.ErrProductNotFound
			}

			// Reserve inventory. Server-side pricing only.
			if err := s.inv.ReserveTx(ctx, tx, it.VariantID, it.Quantity); err != nil {
				return err
			}

			unit := variant.Price
			total += unit * float64(it.Quantity)

			createdItems = append(createdItems, OrderItem{
				ID:          utils.NewUUID(),
				VariantID:   variant.ID,
				ProductName: product.Name,
				SKU:         variant.SKU,
				Quantity:    it.Quantity,
				UnitPrice:   unit,
			})
		}

		orderNumber, err := generateOrderNumber()
		if err != nil {
			return err
		}

		created = Order{
			ID:             utils.NewUUID(),
			UserID:         uid,
			OrderNumber:    orderNumber,
			Status:         "pending",
			TotalAmount:    total,
			IdempotencyKey: req.IdempotencyKey,
		}
		if err := s.repo.CreateTx(ctx, tx, &created); err != nil {
			return err
		}
		for i := range createdItems {
			createdItems[i].OrderID = created.ID
		}
		if err := s.repo.CreateItemsTx(ctx, tx, createdItems); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.toOrderDTO(ctx, &created)
}

func (s *Service) ListByUser(ctx context.Context, userID string) ([]OrderDTO, error) {
	os, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]OrderDTO, 0, len(os))
	for i := range os {
		dto, err := s.toOrderDTO(ctx, &os[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *dto)
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, id string) (*OrderDTO, error) {
	o, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toOrderDTO(ctx, o)
}

func (s *Service) toOrderDTO(ctx context.Context, o *Order) (*OrderDTO, error) {
	items, err := s.repo.Items(ctx, o.ID.String())
	if err != nil {
		return nil, err
	}
	dto := &OrderDTO{
		ID:          o.ID.String(),
		OrderNumber: o.OrderNumber,
		Status:      o.Status,
		TotalAmount: o.TotalAmount,
		Items:       make([]OrderItemDTO, 0, len(items)),
	}
	for _, it := range items {
		dto.Items = append(dto.Items, OrderItemDTO{
			VariantID:   it.VariantID.String(),
			ProductName: it.ProductName,
			SKU:         it.SKU,
			Quantity:    it.Quantity,
			UnitPrice:   it.UnitPrice,
		})
	}
	return dto, nil
}

func generateOrderNumber() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return fmt.Sprintf("ORD-%s-%d", time.Now().Format("20060102"), mustRandHex(b)), nil
}

func mustRandHex(b []byte) string {
	return hex.EncodeToString(b)
}