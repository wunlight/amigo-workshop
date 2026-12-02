package catalog

import "context"

type OperationService struct {
	repo OperationRepository
}

func NewOperationService(repo OperationRepository) *OperationService {
	return &OperationService{repo: repo}
}

func (s *OperationService) Create(ctx context.Context, input OperationInput) (Operation, error) {
	sp, err := NewOperation(input.Name, input.DefaultPrice)
	if err != nil {
		return Operation{}, err
	}
	return s.repo.Create(ctx, sp)
}

func (s *OperationService) List(ctx context.Context) ([]Operation, error) {
	return s.repo.List(ctx)
}

func (s *OperationService) GetByID(ctx context.Context, id string) (Operation, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *OperationService) Update(ctx context.Context, id string, input OperationInput) (Operation, error) {
	sp, err := NewOperation(input.Name, input.DefaultPrice)
	if err != nil {
		return Operation{}, err
	}
	return s.repo.Update(ctx, id, sp)
}
