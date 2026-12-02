package catalog

import "context"

type SparepartService struct {
	repo SparepartRepository
}

func NewSparepartService(repo SparepartRepository) *SparepartService {
	return &SparepartService{repo: repo}
}

func (s *SparepartService) Create(ctx context.Context, input SparepartInput) (Sparepart, error) {
	sp, err := NewSparepart(input.Name, input.DefaultPrice)
	if err != nil {
		return Sparepart{}, err
	}
	return s.repo.Create(ctx, sp)
}

func (s *SparepartService) List(ctx context.Context) ([]Sparepart, error) {
	return s.repo.List(ctx)
}

func (s *SparepartService) GetByID(ctx context.Context, id string) (Sparepart, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *SparepartService) Update(ctx context.Context, id string, input SparepartInput) (Sparepart, error) {
	sp, err := NewSparepart(input.Name, input.DefaultPrice)
	if err != nil {
		return Sparepart{}, err
	}
	return s.repo.Update(ctx, id, sp)
}
