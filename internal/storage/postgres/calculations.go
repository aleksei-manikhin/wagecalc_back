package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

func insertCalculation(ctx context.Context, tx *sql.Tx, calculation domain.Calculation, organizationID string) error {
	_, err := tx.ExecContext(ctx, `
		insert into calculations (
			id,
			organization_id,
			title,
			period_year,
			period_quarter,
			created_at
		)
		values ($1, $2, $3, $4, $5, $6)
	`,
		calculation.ID,
		organizationID,
		calculation.Input.Title,
		calculation.Input.Period.Year,
		int(calculation.Input.Period.Quarter),
		calculation.CreatedAt,
	)

	return err
}
