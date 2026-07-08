package postgres

import (
	"context"
	"database/sql"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

func insertPayrollEntries(ctx context.Context, tx *sql.Tx, calculationID string, employees []domain.EmployeePayroll) error {
	for _, employee := range employees {
		for monthIndex, month := range employee.Months {
			_, err := tx.ExecContext(ctx, `
				insert into payroll_entries (
					calculation_id,
					employee_index,
					month_index,
					total_140_cents,
					gph_160_cents
				)
				values ($1, $2, $3, $4, $5)
			`,
				calculationID,
				employee.EmployeeIndex,
				monthIndex+1,
				month.Total140.GetCents(),
				month.GPH160.GetCents(),
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
