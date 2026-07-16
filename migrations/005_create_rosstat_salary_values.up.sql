CREATE TABLE rosstat_salary_values (
    year integer NOT NULL,
    quarter smallint NOT NULL,
    value_cents bigint NOT NULL,
    source_file_url text NOT NULL,
    file_hash text NOT NULL,
    fetched_at timestamptz NOT NULL,

    PRIMARY KEY (year, quarter),

    CONSTRAINT rosstat_salary_values_year_valid CHECK (year >= 1991),
    CONSTRAINT rosstat_salary_values_quarter_valid CHECK (quarter BETWEEN 1 AND 4),
    CONSTRAINT rosstat_salary_values_value_positive CHECK (value_cents > 0),
    CONSTRAINT rosstat_salary_values_source_url_not_empty CHECK (btrim(source_file_url) <> ''),
    CONSTRAINT rosstat_salary_values_file_hash_not_empty CHECK (btrim(file_hash) <> '')
);