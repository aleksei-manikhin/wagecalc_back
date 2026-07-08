package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

const thresholdSourceManual = "MANUAL"

func insertThreshold(ctx context.Context, tx *sql.Tx, calculationID string, threshold domain.Threshold) error {
	_, err := tx.ExecContext(ctx, `
		insert into thresholds (
			calculation_id,
			value_rf_cents,
			value_region_cents,
			region_code,
			source
		)
		values ($1, $2, $3, $4, $5)
	`,
		calculationID,
		moneyPtrToNullInt64(threshold.ValueRF),
		moneyPtrToNullInt64(threshold.ValueRegion),
		stringPtrToNullString(threshold.RegionCode),
		thresholdSourceManual,
	)
	return err
}
