package orders

import (
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	OrderNumber string    `gorm:"size:64;uniqueIndex;not null"`
	Status      string    `gorm:"size:30;not null;default:pending"`
	TotalAmount float64   `gorm:"type:numeric(12,2);not null"`
	IdempotencyKey string `gorm:"size:128;uniqueIndex"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Order) TableName() string { return "orders" }

type OrderItem struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrderID     uuid.UUID `gorm:"type:uuid;not null"`
	VariantID   uuid.UUID `gorm:"type:uuid;not null"`
	ProductName string    `gorm:"size:255;not null"`
	SKU         string    `gorm:"size:100;not null"`
	Quantity    int       `gorm:"not null"`
	UnitPrice   float64   `gorm:"type:numeric(12,2);not null"`
}

func (OrderItem) TableName() string { return "order_items" }