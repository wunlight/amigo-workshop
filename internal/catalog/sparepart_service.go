package catalog

import "context"

type SparepartService struct {
	repo SparepartRepository
}

func NewSparepartService(repo SparepartRepository) *SparepartService {
	return &SparepartService{repo: repo}
}

func (s *SparepartService) Create(ctx context.Context, input CreateSparepartInput) (Sparepart, error) {
	sp, err := NewSparepart(input.Name, input.DefaultPrice)
	if err != nil {
		return Sparepart{}, err
	}
	return s.repo.Create(ctx, sp)
}

func (s *SparepartService) GetByID(ctx context.Context, id string) (Sparepart, error) {
	return s.repo.GetByID(ctx, id)
}
