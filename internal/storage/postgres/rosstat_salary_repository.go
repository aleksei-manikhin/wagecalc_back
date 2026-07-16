package postgres

import (
	"context"
	"database/sql"
	"errors"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

type RosstatSalaryRepository struct {
	db *sql.DB
}

func NewRosstatSalaryRepository(db *sql.DB) *RosstatSalaryRepository {
	return &RosstatSalaryRepository{db: db}
}

func (r *RosstatSalaryRepository) Get(ctx context.Context, period domain.Period) (domain.RosstatSalaryValue, error) {
	var value domain.RosstatSalaryValue
	var quarter int
	var valueCents int64
	err := r.db.QueryRowContext(ctx, `
		select year, quarter, value_cents, source_file_url, file_hash, fetched_at
		from rosstat_salary_values
		where year = $1 and quarter = $2
	`, period.Year, int(period.Quarter)).Scan(
		&value.Period.Year,
		&quarter,
		&valueCents,
		&value.SourceFileURL,
		&value.FileHash,
		&value.FetchedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RosstatSalaryValue{}, repository.ErrRosstatSalaryNotFound
	}
	if err != nil {
		return domain.RosstatSalaryValue{}, err
	}
	value.Period.Quarter = domain.Quarter(quarter)
	value.Value = domain.NewMoney(valueCents)
	return value, nil
}

func (r *RosstatSalaryRepository) LatestFileHash(ctx context.Context, sourceFileURL string) (string, bool, error) {
	var fileHash string
	err := r.db.QueryRowContext(ctx, `
		select file_hash
		from rosstat_salary_values
		where source_file_url = $1
		order by fetched_at desc
		limit 1
	`, sourceFileURL).Scan(&fileHash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return fileHash, true, nil
}

func (r *RosstatSalaryRepository) UpsertMany(ctx context.Context, values []domain.RosstatSalaryValue) error {
	if len(values) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, value := range values {
		_, err := tx.ExecContext(ctx, `
			insert into rosstat_salary_values (
				year,
				quarter,
				value_cents,
				source_file_url,
				file_hash,
				fetched_at
			)
			values ($1, $2, $3, $4, $5, $6)
			on conflict (year, quarter) do update set
				value_cents = excluded.value_cents,
				source_file_url = excluded.source_file_url,
				file_hash = excluded.file_hash,
				fetched_at = excluded.fetched_at
		`,
			value.Period.Year,
			int(value.Period.Quarter),
			value.Value.GetCents(),
			value.SourceFileURL,
			value.FileHash,
			value.FetchedAt,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
