package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

func insertResultSnapshot(ctx context.Context, tx *sql.Tx, calculation domain.Calculation) error {
	result := calculation.Result
	warningsJSON, err := warningsToJSON(result.Warnings)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		insert into result_snapshots (
			calculation_id,
			threshold_period_year,
			threshold_period_quarter,
			months_with_payments,
			monthly_average_sum_cents,
			quarter_average_cents,
			threshold_used_cents,
			threshold_source,
			delta_cents,
			delta_percent,
			verdict,
			recommendation_type,
			estimated_quarter_fund_change,
			warnings,
			engine_version,
			checked_at
		)
		values($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`,
		calculation.ID,
		result.ThresholdPeriod.Year,
		int(result.ThresholdPeriod.Quarter),
		result.Quarter.MonthsWithPayments,
		result.Quarter.MonthlyAverageSum.GetCents(),
		result.Quarter.Average.GetCents(),
		moneyPtrToNullInt64(result.Threshold.Value),
		string(result.Threshold.Source),
		moneyPtrToNullInt64(result.Comparison.Delta),
		stringPtrToNullString(result.Comparison.DeltaPercent),
		string(result.Comparison.Verdict),
		string(result.Recommendation.Type),
		result.Recommendation.EstimatedQuarterFundChange.GetCents(),
		warningsJSON,
		calculation.EngineVersion,
		result.CheckedAt,
	)
	return err
}
