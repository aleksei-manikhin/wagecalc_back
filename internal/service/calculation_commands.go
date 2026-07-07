package service

import (
	"context"
	"time"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

type IDGenerator interface {
	NewID() string
}

type CalculationService struct {
	repo        repository.CalculationRepository
	idGenerator IDGenerator
	now         func() time.Time
}

func NewCalculationService(repo repository.CalculationRepository, idGenerator IDGenerator) *CalculationService {
	return &CalculationService{
		repo:        repo,
		idGenerator: idGenerator,
		now:         time.Now,
	}
}

func (s *CalculationService) EvaluateCalculation(ctx context.Context, input domain.CalculationInput) (domain.CalculationResult, error) {
	checkedAt := s.now()
	return s.evaluateAt(input, checkedAt)
}

func (s *CalculationService) CreateCalculation(ctx context.Context, input domain.CalculationInput) (domain.Calculation, error) {
	now := s.now()
	result, err := s.evaluateAt(input, now)
	if err != nil {
		return domain.Calculation{}, err
	}
	calculation := domain.Calculation{
		ID:            s.idGenerator.NewID(),
		Input:         input,
		Result:        result,
		EngineVersion: domain.EngineVersion,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.repo.Create(ctx, calculation); err != nil {
		return domain.Calculation{}, err
	}
	return calculation, nil
}

func (s *CalculationService) UpdateCalculation(ctx context.Context, id string, input domain.CalculationInput) (domain.Calculation, error) {
	existingCalculation, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return domain.Calculation{}, err
	}
	now := s.now()
	result, err := s.evaluateAt(input, now)
	if err != nil {
		return domain.Calculation{}, err
	}
	calculation := domain.Calculation{
		ID:            id,
		Input:         input,
		Result:        result,
		EngineVersion: domain.EngineVersion,
		CreatedAt:     existingCalculation.CreatedAt,
		UpdatedAt:     now,
	}
	if err := s.repo.Update(ctx, calculation); err != nil {
		return domain.Calculation{}, err
	}
	return calculation, nil
}

func (s *CalculationService) evaluateAt(input domain.CalculationInput, checkedAt time.Time) (domain.CalculationResult, error) {
	evaluator := &CalculationEvaluator{
		now: func() time.Time {
			return checkedAt
		},
	}
	return evaluator.Evaluate(input)
}

func (s *CalculationService) DeleteCalculation(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
