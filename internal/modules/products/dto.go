package products

type ProductDTO struct {
	ID          string       `json:"id"`
	CategoryID  string       `json:"category_id,omitempty"`
	BrandID     string       `json:"brand_id,omitempty"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Description string       `json:"description,omitempty"`
	Status      string       `json:"status"`
	Variants    []VariantDTO `json:"variants,omitempty"`
}

type VariantDTO struct {
	ID    string  `json:"id"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type CreateProductRequest struct {
	CategoryID  string `json:"category_id" validate:"omitempty,uuid"`
	BrandID     string `json:"brand_id" validate:"omitempty,uuid"`
	Name        string `json:"name" validate:"required,min=2,max=255"`
	Slug        string `json:"slug" validate:"required,min=2,max=255"`
	Description string `json:"description"`
	Status      string `json:"status" validate:"omitempty,oneof=draft active archived"`
}

type UpdateProductRequest struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=255"`
	Description string `json:"description"`
	Status      string `json:"status" validate:"omitempty,oneof=draft active archived"`
}

type CreateVariantRequest struct {
	SKU        string                 `json:"sku" validate:"required,min=3,max=100"`
	Price      float64                `json:"price" validate:"required,gt=0"`
	Attributes map[string]interface{} `json:"attributes"`
}

type ProductFilter struct {
	Search    string
	Category  string
	Brand     string
	Status    string
	MinPrice  *float64
	MaxPrice  *float64
	SortBy    string
	SortOrder string
	Page      int
	Limit     int
}