package service

import (
	"context"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

func (s *CalculationService) GetCalculation(ctx context.Context, id string) (domain.Calculation, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CalculationService) ListCalculations(ctx context.Context, filter repository.CalculationListFilter) ([]domain.CalculationSummary, error) {
	return s.repo.List(ctx, filter)
}
