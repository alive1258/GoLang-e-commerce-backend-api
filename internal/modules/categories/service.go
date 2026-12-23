package categories

import (
	"context"
	"encoding/json"
	"errors"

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

func (s *Service) Create(ctx context.Context, req CreateRequest) (*CategoryDTO, error) {
	c := &Category{
		ID:   utils.NewUUID(),
		Name: req.Name,
		Slug: req.Slug,
	}
	if req.ParentID != "" {
		pid, err := uuid.Parse(req.ParentID)
		if err != nil {
			return nil, apperrors.ErrInvalidInput
		}
		c.ParentID = &pid
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	s.repo.InvalidateCache(ctx)
	return toDTO(c), nil
}

func (s *Service) List(ctx context.Context) ([]CategoryDTO, error) {
	if cached, err := s.repo.GetCachedAll(ctx); err == nil && cached != "" {
		var out []CategoryDTO
		if json.Unmarshal([]byte(cached), &out) == nil {
			return out, nil
		}
	}
	cs, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]CategoryDTO, 0, len(cs))
	for i := range cs {
		out = append(out, *toDTO(&cs[i]))
	}
	if b, err := json.Marshal(out); err == nil {
		_ = s.repo.SetCachedAll(ctx, string(b))
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, id string) (*CategoryDTO, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDTO(c), nil
}

func (s *Service) GetBySlug(ctx context.Context, slug string) (*CategoryDTO, error) {
	c, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	return toDTO(c), nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*CategoryDTO, error) {
	fields := map[string]interface{}{}
	if req.Name != "" {
		fields["name"] = req.Name
	}
	if req.ParentID != "" {
		fields["parent_id"] = req.ParentID
	}
	if len(fields) > 0 {
		if err := s.repo.Update(ctx, id, fields); err != nil {
			return nil, err
		}
	}
	s.repo.InvalidateCache(ctx)
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, apperrors.ErrCategoryNotFound) {
			return err
		}
		return err
	}
	s.repo.InvalidateCache(ctx)
	return nil
}

func toDTO(c *Category) *CategoryDTO {
	d := &CategoryDTO{
		ID:   c.ID.String(),
		Name: c.Name,
		Slug: c.Slug,
	}
	if c.ParentID != nil {
		d.ParentID = c.ParentID.String()
	}
	return d
}