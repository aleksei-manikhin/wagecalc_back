package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

func insertMonthlyResults(ctx context.Context, tx *sql.Tx, calculationID string, monthlyResults []domain.MonthlyResult) error {
	for _, result := range monthlyResults {
		_, err := tx.ExecContext(ctx, `
			insert into monthly_results (
				calculation_id,
				month_index,
				labor_payment_sum_cents,
				headcount,
				average_cents,
				included_in_quarter_average
			)
			values ($1, $2, $3, $4, $5, $6)
		`,
			calculationID,
			result.MonthIndex,
			result.LaborPaymentSum.GetCents(),
			result.Headcount,
			result.Average.GetCents(),
			result.IncludedInQuarterAverage,
		)
		if err != nil {
			return err
		}
	}
	return nil
}
