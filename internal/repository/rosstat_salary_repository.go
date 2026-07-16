package repository

import (
	"context"
	"errors"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

var ErrRosstatSalaryNotFound = errors.New("rosstat salary value not found")

type RosstatSalaryRepository interface {
	Get(ctx context.Context, period domain.Period) (domain.RosstatSalaryValue, error)
	LatestFileHash(ctx context.Context, sourceFileURL string) (string, bool, error)
	UpsertMany(ctx context.Context, values []domain.RosstatSalaryValue) error
}
