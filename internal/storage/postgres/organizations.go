package postgres

import (
	"context"
	"database/sql"
	"errors"
)

func getOrCreateOrganization(ctx context.Context, tx *sql.Tx, name string) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		select id
		from organizations
		where lower(name) = lower($1)
	`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	err = tx.QueryRowContext(ctx, `
		insert into organizations (name)
		values ($1)
		returning id
	`, name).Scan(&id)

	if err != nil {
		return "", err
	}
	return id, nil
}
