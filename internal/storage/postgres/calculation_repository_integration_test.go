package postgres

import (
	"context"
	"database/sql"
	"os"
	"reflect"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/service"
)

func TestCalculationRepository_Integration_CreateAndGetByID(t *testing.T) {
	assertCalculationRoundTrip(t, domain.Threshold{
		ValueRF: integrationMoneyPtr(6_000_000),
	})
}

func TestCalculationRepository_Integration_NoThresholdRoundTrip(t *testing.T) {
	assertCalculationRoundTrip(t, domain.Threshold{})
}

func assertCalculationRoundTrip(t *testing.T, threshold domain.Threshold) {
	t.Helper()

	repo, db := openIntegrationRepository(t)
	userID := createIntegrationUser(t, db)
	want := integrationCalculation(t, threshold)
	want.CreatedByUserID = userID
	if err := repo.Create(context.Background(), want); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.GetByID(context.Background(), userID, want.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	// PostgreSQL не сохраняет monotonic-часть time.Time.
	want.CreatedAt = want.CreatedAt.UTC()
	want.Result.CheckedAt = want.Result.CheckedAt.UTC()
	got.CreatedAt = got.CreatedAt.UTC()
	got.Result.CheckedAt = got.Result.CheckedAt.UTC()

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetByID() result differs:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func openIntegrationRepository(t *testing.T) (*CalculationRepository, *sql.DB) {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("PingContext() error = %v", err)
	}
	_, err = db.Exec(`
		TRUNCATE result_snapshots, monthly_results, thresholds,
	payroll_entries, calculations, organization_members,
	sessions, auth_identities, users, organizations CASCADE
	`)
	if err != nil {
		t.Fatalf("truncate database: %v", err)
	}

	return NewCalculationRepository(db), db
}

func integrationCalculation(t *testing.T, threshold domain.Threshold) domain.Calculation {
	t.Helper()

	input := domain.CalculationInput{
		OrgName:   "Integration Company",
		Title:     "Integration Calculation",
		Period:    domain.Period{Year: 2026, Quarter: domain.Quarter3},
		Threshold: threshold,
		Employees: []domain.EmployeePayroll{
			{
				EmployeeIndex: 1,
				Months: [3]domain.MonthPayroll{
					{Total140: domain.NewMoney(10_000_000)},
					{Total140: domain.NewMoney(10_000), GPH160: domain.NewMoney(20_000)},
					{Total140: domain.NewMoney(9_000_000), GPH160: domain.NewMoney(1_000_000)},
				},
			},
		},
	}

	result, err := service.NewCalculationEvaluator().Evaluate(input)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}

	fixedTime := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	result.CheckedAt = fixedTime

	return domain.Calculation{
		ID:            "integration-calculation-id",
		Input:         input,
		Result:        result,
		EngineVersion: domain.EngineVersion,
		CreatedAt:     fixedTime,
	}
}

func integrationMoneyPtr(cents int64) *domain.Money {
	value := domain.NewMoney(cents)
	return &value
}

func createIntegrationUser(t *testing.T, db *sql.DB) string {
	t.Helper()

	var id string
	err := db.QueryRow(`
		insert into users (email, display_name, created_at, updated_at)
		values ('integration@example.com', 'Integration User', now(), now())
		returning id
	`).Scan(&id)
	if err != nil {
		t.Fatalf("create integration user: %v", err)
	}

	return id
}
