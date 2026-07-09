package postgres

import (
	"context"
	"database/sql"
	"time"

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
			estimated_quarter_fund_change_cents,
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

func getResultSnapshot(ctx context.Context, db *sql.DB, calculationID string) (domain.CalculationResult, string, error) {
	row := db.QueryRowContext(ctx, `
		select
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
			estimated_quarter_fund_change_cents,
			warnings,
			engine_version,
			checked_at
		from result_snapshots
		where calculation_id = $1
	`, calculationID)
	var thresholdPeriodYear int
	var thresholdPeriodQuarter int
	var monthsWithPayments int
	var monthlyAverageSumCents int64
	var quarterAverageCents int64
	var thresholdUsed sql.NullInt64
	var thresholdSource string
	var delta sql.NullInt64
	var deltaPercent sql.NullString
	var verdict string
	var recommendationType string
	var estimatedQuarterFundChange int64
	var warningsJSON []byte
	var engineVersion string
	var checkedAt time.Time
	if err := row.Scan(
		&thresholdPeriodYear,
		&thresholdPeriodQuarter,
		&monthsWithPayments,
		&monthlyAverageSumCents,
		&quarterAverageCents,
		&thresholdUsed,
		&thresholdSource,
		&delta,
		&deltaPercent,
		&verdict,
		&recommendationType,
		&estimatedQuarterFundChange,
		&warningsJSON,
		&engineVersion,
		&checkedAt,
	); err != nil {
		return domain.CalculationResult{}, "", err
	}
	warnings, err := warningsFromJSON(warningsJSON)
	if err != nil {
		return domain.CalculationResult{}, "", err
	}
	salaryChange := domain.NewMoney(0)
	deltaMoney := nullInt64ToMoneyPtr(delta)
	if deltaMoney != nil {
		salaryChange = deltaMoney.Abs()
	}
	result := domain.CalculationResult{
		ThresholdPeriod: domain.Period{Year: thresholdPeriodYear, Quarter: domain.Quarter(thresholdPeriodQuarter)},
		Quarter:         domain.QuarterResult{MonthsWithPayments: monthsWithPayments, MonthlyAverageSum: domain.NewMoney(monthlyAverageSumCents), Average: domain.NewMoney(quarterAverageCents)},
		Threshold:       domain.ResolvedThreshold{Value: nullInt64ToMoneyPtr(thresholdUsed), Source: domain.ThresholdSource(thresholdSource)},
		Comparison:      domain.ComparisonResult{Delta: deltaMoney, DeltaPercent: nullStringToStringPtr(deltaPercent), Verdict: domain.Verdict(verdict)},
		Recommendation:  domain.RecommendationResult{Type: domain.RecommendationType(recommendationType), SalaryChangePerEmployeePerMonth: salaryChange, EstimatedQuarterFundChange: domain.NewMoney(estimatedQuarterFundChange)},
		Warnings:        warnings,
		CheckedAt:       checkedAt,
	}
	return result, engineVersion, nil
}
