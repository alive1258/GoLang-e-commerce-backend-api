package categories

type CategoryDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	ParentID string `json:"parent_id,omitempty"`
}

type CreateRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=255"`
	Slug     string `json:"slug" validate:"required,min=2,max=255"`
	ParentID string `json:"parent_id" validate:"omitempty,uuid"`
}

type UpdateRequest struct {
	Name     string `json:"name" validate:"omitempty,min=2,max=255"`
	ParentID string `json:"parent_id" validate:"omitempty,uuid"`
}