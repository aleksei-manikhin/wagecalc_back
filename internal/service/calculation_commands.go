package service

import (
	"context"
	"errors"
	"time"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

type RosstatSalaryReader interface {
	Get(ctx context.Context, period domain.Period) (domain.RosstatSalaryValue, error)
}

type IDGenerator interface {
	NewID() string
}

type CalculationService struct {
	repo          repository.CalculationRepository
	rosstatSalary RosstatSalaryReader
	idGenerator   IDGenerator
	now           func() time.Time
}

func NewCalculationService(repo repository.CalculationRepository, rosstatSalary RosstatSalaryReader, idGenerator IDGenerator) *CalculationService {
	return &CalculationService{
		repo:          repo,
		rosstatSalary: rosstatSalary,
		idGenerator:   idGenerator,
		now:           time.Now,
	}
}

func (s *CalculationService) CreateCalculation(ctx context.Context, userID string, input domain.CalculationInput) (domain.Calculation, error) {
	now := s.now()
	input, err := s.fillRosstatThreshold(ctx, input)
	if err != nil {
		return domain.Calculation{}, err
	}
	result, err := s.evaluateAt(input, now)
	if err != nil {
		return domain.Calculation{}, err
	}
	calculation := domain.Calculation{
		ID:              s.idGenerator.NewID(),
		Input:           input,
		Result:          result,
		EngineVersion:   domain.EngineVersion,
		CreatedByUserID: userID,
		CreatedAt:       now,
	}
	if err := s.repo.Create(ctx, calculation); err != nil {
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

func (s *CalculationService) DeleteCalculation(ctx context.Context, userID string, id string) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *CalculationService) fillRosstatThreshold(ctx context.Context, input domain.CalculationInput) (domain.CalculationInput, error) {
	if input.Threshold.ValueRF != nil {
		return input, nil
	}
	if s.rosstatSalary == nil {
		return input, nil
	}

	thresholdPeriod := input.Period.PreviousQuarter()
	value, err := s.rosstatSalary.Get(ctx, thresholdPeriod)
	if err != nil {
		if errors.Is(err, repository.ErrRosstatSalaryNotFound) {
			return input, nil
		}
		return domain.CalculationInput{}, err
	}

	valueRF := value.Value
	input.Threshold.ValueRF = &valueRF
	input.Threshold.Source = domain.ThresholdInputSourceRosstat

	return input, nil
}
