package products

import (
	"time"

	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CategoryID  *uuid.UUID `gorm:"type:uuid"`
	BrandID     *uuid.UUID `gorm:"type:uuid"`
	Name        string     `gorm:"size:255;not null"`
	Slug        string     `gorm:"size:255;uniqueIndex;not null"`
	Description string     `gorm:"type:text"`
	Status      string     `gorm:"size:30;not null;default:draft"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Product) TableName() string { return "products" }

type ProductVariant struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductID uuid.UUID `gorm:"type:uuid;not null"`
	SKU       string    `gorm:"size:100;uniqueIndex;not null"`
	Price     float64   `gorm:"type:numeric(12,2);not null"`
	Attributes string   `gorm:"type:jsonb;not null;default:'{}'"`
	CreatedAt time.Time
}

func (ProductVariant) TableName() string { return "product_variants" }