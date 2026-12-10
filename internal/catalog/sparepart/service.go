package sparepart

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, payload SparepartPayload) (SparepartResponse, error) {
	validSp, err := ValidateSparepart(payload.Name, payload.DefaultPrice)
	if err != nil {
		return SparepartResponse{}, err
	}

	sp, err := s.repo.Insert(ctx, validSp)
	if err != nil {
		return SparepartResponse{}, err
	}

	return toSparepartResponse(sp), nil
}

func (s *Service) List(ctx context.Context, search string) ([]SparepartResponse, error) {
	sps, err := s.repo.List(ctx, search)
	if err != nil {
		return nil, err
	}

	spareparts := make([]SparepartResponse, 0, len(sps))

	for _, sp := range sps {
		spareparts = append(spareparts, toSparepartResponse(sp))
	}

	return spareparts, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (SparepartResponse, error) {
	sp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return SparepartResponse{}, err
	}

	return toSparepartResponse(sp), nil
}

func (s *Service) Update(ctx context.Context, id string, payload SparepartPayload) (SparepartResponse, error) {
	validSp, err := ValidateSparepart(payload.Name, payload.DefaultPrice)
	if err != nil {
		return SparepartResponse{}, err
	}

	sp, err := s.repo.Update(ctx, id, validSp)
	if err != nil {
		return SparepartResponse{}, err
	}

	return toSparepartResponse(sp), nil
}

func (s *Service) Activate(ctx context.Context, id string) (SparepartResponse, error) {
	sp, err := s.repo.Activate(ctx, id)
	if err != nil {
		return SparepartResponse{}, err
	}

	return toSparepartResponse(sp), nil
}

func (s *Service) Deactivate(ctx context.Context, id string) (SparepartResponse, error) {
	sp, err := s.repo.Deactivate(ctx, id)
	if err != nil {
		return SparepartResponse{}, err
	}

	return toSparepartResponse(sp), nil
}

func toSparepartResponse(sp SparepartRecord) SparepartResponse {
	return SparepartResponse{
		ID:           sp.ID,
		Name:         sp.Name,
		DefaultPrice: sp.DefaultPrice,
		CreatedAt:    sp.CreatedAt,
		UpdatedAt:    sp.UpdatedAt,
	}
}