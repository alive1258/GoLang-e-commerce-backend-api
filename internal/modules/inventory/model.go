package inventory

import (
	"time"

	"github.com/google/uuid"
)

type Inventory struct {
	VariantID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	AvailableQuantity int       `gorm:"not null;default:0"`
	ReservedQuantity  int       `gorm:"not null;default:0"`
	UpdatedAt         time.Time
}

func (Inventory) TableName() string { return "inventories" }

type InventoryMovement struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	VariantID    uuid.UUID `gorm:"type:uuid;not null"`
	Quantity     int       `gorm:"not null"`
	MovementType string    `gorm:"size:30;not null"`
	Reason       string    `gorm:"size:255"`
	CreatedAt    time.Time
}

func (InventoryMovement) TableName() string { return "inventory_movements" }