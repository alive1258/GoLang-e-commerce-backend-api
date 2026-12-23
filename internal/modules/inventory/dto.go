package inventory

type InventoryDTO struct {
	VariantID         string `json:"variant_id"`
	AvailableQuantity int    `json:"available_quantity"`
	ReservedQuantity  int    `json:"reserved_quantity"`
}

type AdjustmentRequest struct {
	VariantID string `json:"variant_id" validate:"required,uuid"`
	Delta     int    `json:"delta" validate:"required,ne=0"`
	Reason    string `json:"reason" validate:"required,min=2,max=255"`
}