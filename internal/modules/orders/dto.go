package orders

type CheckoutItem struct {
	VariantID string `json:"variant_id" validate:"required,uuid"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}

type CheckoutRequest struct {
	Items          []CheckoutItem `json:"items" validate:"required,min=1,dive"`
	IdempotencyKey string         `json:"idempotency_key" validate:"required,min=8,max=128"`
}

type OrderDTO struct {
	ID          string         `json:"id"`
	OrderNumber string         `json:"order_number"`
	Status      string         `json:"status"`
	TotalAmount float64        `json:"total_amount"`
	Items       []OrderItemDTO `json:"items,omitempty"`
}

type OrderItemDTO struct {
	VariantID   string  `json:"variant_id"`
	ProductName string  `json:"product_name"`
	SKU         string  `json:"sku"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unit_price"`
}