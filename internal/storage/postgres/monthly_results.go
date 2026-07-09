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

func getMonthlyResults(ctx context.Context, db *sql.DB, calculationID string) ([]domain.MonthlyResult, error) {
	rows, err := db.QueryContext(ctx, `
		select
			month_index,
			labor_payment_sum_cents,
			headcount,
			average_cents,
			included_in_quarter_average
		from monthly_results
		where calculation_id = $1
		order by month_index
	`, calculationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	monthlyResults := make([]domain.MonthlyResult, 0, domain.CountMonth)
	for rows.Next() {
		var monthIndex int
		var laborPaymentSum int64
		var headcount int
		var average int64
		var includedInQuarterAverage bool
		if err := rows.Scan(
			&monthIndex,
			&laborPaymentSum,
			&headcount,
			&average,
			&includedInQuarterAverage,
		); err != nil {
			return nil, err
		}
		monthlyResult := domain.MonthlyResult{
			MonthIndex:               monthIndex,
			LaborPaymentSum:          domain.NewMoney(laborPaymentSum),
			Headcount:                headcount,
			Average:                  domain.NewMoney(average),
			IncludedInQuarterAverage: includedInQuarterAverage,
		}
		monthlyResults = append(monthlyResults, monthlyResult)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return monthlyResults, nil
}
