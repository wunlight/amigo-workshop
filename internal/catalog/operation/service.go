package operation

import "context"

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, payload OperationPayload) (OperationResponse, error) {
	validOp, err := ValidateOperation(payload.Name, payload.DefaultPrice)
	if err != nil {
		return OperationResponse{}, err
	}

	op, err := s.repo.Insert(ctx, validOp)
	if err != nil {
		return OperationResponse{}, err
	}

	return toOperationResponse(op), nil
}

func (s *Service) List(ctx context.Context, search string) ([]OperationResponse, error) {
	ops, err := s.repo.List(ctx, search)
	if err != nil {
		return nil, err
	}

	operations := make([]OperationResponse, 0, len(ops))

	for _, op := range ops {
		operations = append(operations, toOperationResponse(op))
	}

	return operations, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (OperationResponse, error) {
	op, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return OperationResponse{}, err
	}

	return toOperationResponse(op), nil
}

func (s *Service) Update(ctx context.Context, id string, payload OperationPayload) (OperationResponse, error) {
	validOp, err := ValidateOperation(payload.Name, payload.DefaultPrice)
	if err != nil {
		return OperationResponse{}, err
	}

	op, err := s.repo.Update(ctx, id, validOp)
	if err != nil {
		return OperationResponse{}, err
	}

	return toOperationResponse(op), nil
}

func (s *Service) Activate(ctx context.Context, id string) (OperationResponse, error) {
	op, err := s.repo.Activate(ctx, id)
	if err != nil {
		return OperationResponse{}, err
	}

	return toOperationResponse(op), nil
}

func (s *Service) Deactivate(ctx context.Context, id string) (OperationResponse, error) {
	op, err := s.repo.Deactivate(ctx, id)
	if err != nil {
		return OperationResponse{}, err
	}

	return toOperationResponse(op), nil
}

func toOperationResponse(op OperationRecord) OperationResponse {
	return OperationResponse{
		ID:           op.ID,
		Name:         op.Name,
		DefaultPrice: op.DefaultPrice,
		CreatedAt:    op.CreatedAt,
		UpdatedAt:    op.UpdatedAt,
	}
}
