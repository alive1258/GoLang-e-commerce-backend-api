package products

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	apperrors "github.com/alive1258/commercecore/internal/common/errors"
	"github.com/alive1258/commercecore/internal/common/utils"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateProductRequest) (*ProductDTO, error) {
	p := &Product{
		ID:          utils.NewUUID(),
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Status:      req.Status,
	}
	if p.Status == "" {
		p.Status = "draft"
	}
	if req.CategoryID != "" {
		cid, err := uuid.Parse(req.CategoryID)
		if err != nil {
			return nil, apperrors.ErrInvalidInput
		}
		p.CategoryID = &cid
	}
	if req.BrandID != "" {
		bid, err := uuid.Parse(req.BrandID)
		if err != nil {
			return nil, apperrors.ErrInvalidInput
		}
		p.BrandID = &bid
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return toProductDTO(p), nil
}

func (s *Service) Get(ctx context.Context, id string) (*ProductDTO, error) {
	if cached, err := s.repo.GetCached(ctx, id); err == nil && cached != "" {
		var out ProductDTO
		if json.Unmarshal([]byte(cached), &out) == nil {
			return &out, nil
		}
	}
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	dto := toProductDTO(p)
	if b, err := json.Marshal(dto); err == nil {
		_ = s.repo.SetCached(ctx, id, string(b))
	}
	return dto, nil
}

func (s *Service) GetBySlug(ctx context.Context, slug string) (*ProductDTO, error) {
	p, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	return toProductDTO(p), nil
}

func (s *Service) List(ctx context.Context, f ProductFilter) ([]ProductDTO, int64, error) {
	ps, total, err := s.repo.FindWithFilter(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	out := make([]ProductDTO, 0, len(ps))
	for i := range ps {
		out = append(out, *toProductDTO(&ps[i]))
	}
	return out, total, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateProductRequest) (*ProductDTO, error) {
	fields := map[string]interface{}{}
	if req.Name != "" {
		fields["name"] = req.Name
	}
	if req.Description != "" {
		fields["description"] = req.Description
	}
	if req.Status != "" {
		fields["status"] = req.Status
	}
	if len(fields) > 0 {
		if err := s.repo.Update(ctx, id, fields); err != nil {
			return nil, err
		}
	}
	s.repo.InvalidateCache(ctx, id)
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	s.repo.InvalidateCache(ctx, id)
	return nil
}

func (s *Service) AddVariant(ctx context.Context, productID string, req CreateVariantRequest) (*VariantDTO, error) {
	pid, err := uuid.Parse(productID)
	if err != nil {
		return nil, apperrors.ErrInvalidInput
	}
	attrBytes, _ := json.Marshal(req.Attributes)
	v := &ProductVariant{
		ID:         utils.NewUUID(),
		ProductID:  pid,
		SKU:        req.SKU,
		Price:      req.Price,
		Attributes: string(attrBytes),
	}
	if err := s.repo.CreateVariant(ctx, v); err != nil {
		return nil, err
	}
	return &VariantDTO{ID: v.ID.String(), SKU: v.SKU, Price: v.Price}, nil
}

func (s *Service) ListVariants(ctx context.Context, productID string) ([]VariantDTO, error) {
	vs, err := s.repo.FindVariants(ctx, productID)
	if err != nil {
		return nil, err
	}
	out := make([]VariantDTO, 0, len(vs))
	for _, v := range vs {
		out = append(out, VariantDTO{ID: v.ID.String(), SKU: v.SKU, Price: v.Price})
	}
	return out, nil
}

func toProductDTO(p *Product) *ProductDTO {
	d := &ProductDTO{
		ID:          p.ID.String(),
		Name:        p.Name,
		Slug:        p.Slug,
		Description: p.Description,
		Status:      p.Status,
	}
	if p.CategoryID != nil {
		d.CategoryID = p.CategoryID.String()
	}
	if p.BrandID != nil {
		d.BrandID = p.BrandID.String()
	}
	return d
}