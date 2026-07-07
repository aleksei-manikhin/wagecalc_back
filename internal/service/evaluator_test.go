package service

import (
	"testing"
	"time"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

func TestCalculationEvaluator_Evaluate_FNSTestVector(t *testing.T) {
	fixedTime := time.Date(2026, 7, 6, 12, 0, 0, 0, time.UTC)
	evaluator := &CalculationEvaluator{
		now: func() time.Time {
			return fixedTime
		},
	}
	valueRF := domain.NewMoney(6132867)
	input := domain.CalculationInput{
		OrgRef:        nil,
		Period:        domain.Period{Year: 2026, Quarter: domain.Quarter3},
		ProcedureType: domain.ProcedureTypeObtain,
		Threshold: domain.Threshold{
			ValueRF:     &valueRF,
			ValueRegion: nil,
			RegionCode:  nil,
		},
		Employees: employeesFromMonthlyPayments([][3]int64{
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{6473300, 6489500, 6507800},
			{0, 6489500, 6507800},
		}),
	}
	result, err := evaluator.Evaluate(input)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if result.ThresholdPeriod.Year != 2026 {
		t.Fatalf("ThresholdPeriod.Year = %d, want 2026", result.ThresholdPeriod.Year)
	}
	if result.ThresholdPeriod.Quarter != domain.Quarter2 {
		t.Fatalf("ThresholdPeriod.Quarter = %d, want %d", result.ThresholdPeriod.Quarter, domain.Quarter2)
	}
	if len(result.MonthlyResults) != 3 {
		t.Fatalf("len(MonthlyResults) = %d, want 3", len(result.MonthlyResults))
	}
	assertMonthlyResult(t, result.MonthlyResults[0], 1, 71206300, 11, 6473300, true)
	assertMonthlyResult(t, result.MonthlyResults[1], 2, 77874000, 12, 6489500, true)
	assertMonthlyResult(t, result.MonthlyResults[2], 3, 78093600, 12, 6507800, true)
	assertMoney(t, result.Quarter.MonthlyAverageSum, 19470600, "Quarter.MonthlyAverageSum")
	assertMoney(t, result.Quarter.Average, 6490200, "Quarter.Average")

	if result.Quarter.MonthsWithPayments != 3 {
		t.Fatalf("Quarter.MonthsWithPayments = %d, want 3", result.Quarter.MonthsWithPayments)
	}

	if result.Threshold.Source != domain.ThresholdSourceRF {
		t.Fatalf("Threshold.Source = %s, want %s", result.Threshold.Source, domain.ThresholdSourceRF)
	}

	if result.Threshold.Value == nil {
		t.Fatal("Threshold.Value = nil, want 61328.67")
	}

	assertMoney(t, *result.Threshold.Value, 6132867, "Threshold.Value")

	if result.Comparison.Verdict != domain.VerdictPass {
		t.Fatalf("Comparison.Verdict = %s, want %s", result.Comparison.Verdict, domain.VerdictPass)
	}

	if result.Comparison.Delta == nil {
		t.Fatal("Comparison.Delta = nil, want 3573.33")
	}

	assertMoney(t, *result.Comparison.Delta, 357333, "Comparison.Delta")

	if result.Recommendation.Type != domain.RecommendationCanDecrease {
		t.Fatalf("Recommendation.Type = %s, want %s", result.Recommendation.Type, domain.RecommendationCanDecrease)
	}

	if len(result.Warnings) != 0 {
		t.Fatalf("len(Warnings) = %d, want 0", len(result.Warnings))
	}

	if !result.CheckedAt.Equal(fixedTime) {
		t.Fatalf("CheckedAt = %s, want %s", result.CheckedAt, fixedTime)
	}
	assertMoney(t, result.Recommendation.SalaryChangePerEmployeePerMonth, 357333, "Recommendation.SalaryChangePerEmployeePerMonth")
	assertMoney(t, result.Recommendation.EstimatedQuarterFundChange, 12506655, "Recommendation.EstimatedQuarterFundChange")
}

func employeesFromMonthlyPayments(payments [][3]int64) []domain.EmployeePayroll {
	employees := make([]domain.EmployeePayroll, 0, len(payments))

	for i, payment := range payments {
		employees = append(employees, domain.EmployeePayroll{
			EmployeeIndex: i + 1,
			Months: [3]domain.MonthPayroll{
				{Total140: domain.NewMoney(payment[0]), GPH160: domain.NewMoney(0)},
				{Total140: domain.NewMoney(payment[1]), GPH160: domain.NewMoney(0)},
				{Total140: domain.NewMoney(payment[2]), GPH160: domain.NewMoney(0)},
			},
		})
	}

	return employees
}

func assertMonthlyResult(t *testing.T, got domain.MonthlyResult, wantMonthIndex int, wantLaborPaymentSum int64, wantHeadcount int, wantAverage int64, wantIncluded bool) {
	t.Helper()
	if got.MonthIndex != wantMonthIndex {
		t.Fatalf("MonthIndex = %d, want %d", got.MonthIndex, wantMonthIndex)
	}
	assertMoney(t, got.LaborPaymentSum, wantLaborPaymentSum, "LaborPaymentSum")
	if got.Headcount != wantHeadcount {
		t.Fatalf("Headcount = %d, want %d", got.Headcount, wantHeadcount)
	}
	assertMoney(t, got.Average, wantAverage, "Average")
	if got.IncludedInQuarterAverage != wantIncluded {
		t.Fatalf("IncludedInQuarterAverage = %v, want %v", got.IncludedInQuarterAverage, wantIncluded)
	}
}

func assertMoney(t *testing.T, got domain.Money, wantCents int64, field string) {
	t.Helper()
	if got.GetCents() != wantCents {
		t.Fatalf("%s = %s, want %s", field, got.String(), domain.NewMoney(wantCents).String())
	}
}
