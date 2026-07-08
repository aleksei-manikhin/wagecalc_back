package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

type CalculationRepository struct {
	db *sql.DB
}

var _ repository.CalculationRepository = (*CalculationRepository)(nil)

func NewCalculationRepository(db *sql.DB) *CalculationRepository {
	return &CalculationRepository{
		db: db,
	}
}

func (r *CalculationRepository) Create(ctx context.Context, calculation domain.Calculation) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	organizationID, err := getOrCreateOrganization(ctx, tx, calculation.Input.OrgName)
	if err != nil {
		return err
	}
	if err := insertCalculation(ctx, tx, calculation, organizationID); err != nil {
		return err
	}
	if err := insertThreshold(ctx, tx, calculation.ID, calculation.Input.Threshold); err != nil {
		return err
	}
	if err := insertPayrollEntries(ctx, tx, calculation.ID, calculation.Input.Employees); err != nil {
		return err
	}
	if err := insertMonthlyResults(ctx, tx, calculation.ID, calculation.Result.MonthlyResults); err != nil {
		return err
	}
	if err := insertResultSnapshot(ctx, tx, calculation); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *CalculationRepository) GetByID(ctx context.Context, id string) (domain.Calculation, error) {
	return domain.Calculation{}, repository.ErrCalculationNotFound
}

func (r *CalculationRepository) List(ctx context.Context, filter repository.CalculationListFilter) ([]domain.CalculationSummary, error) {
	return nil, nil
}

func (r *CalculationRepository) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `delete from calculations where id = $1`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return repository.ErrCalculationNotFound
	}

	return nil
}
