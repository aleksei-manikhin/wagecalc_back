package domain

import "time"

type Verdict string

const (
	VerdictPass        Verdict = "PASS"
	VerdictFail        Verdict = "FAIL"
	VerdictNoThreshold Verdict = "NO_THRESHOLD"
)

type WarningCode string

const (
	WarningGPHGreaterThanTotal WarningCode = "GPH_GREATER_THAN_TOTAL"
)

type CalculationWarning struct {
	Code          WarningCode
	Message       string
	EmployeeIndex *int
	MonthIndex    *int
}

type MonthlyResult struct {
	Index                    int
	MonthNumber              int
	Sum                      Money
	Headcount                int
	Average                  Money
	IncludedInQuarterAverage bool
}

type QuarterResult struct {
	MonthsWithPayments int
	Average            Money
}

type ComparisonResult struct {
	CompanyAverage Money
	Threshold      *Money
	Delta          *Money
	DeltaPercent   *string
	Verdict        Verdict
}

type PlanningResult struct {
	RaisePerEmployeePerMonth Money
	EstimatedExtraFund       Money
}

type CalculationResult struct {
	Period          Period
	ThresholdPeriod Period
	Months          []MonthlyResult
	Quarter         QuarterResult
	Threshold       ResolvedThreshold
	Comparison      ComparisonResult
	Planning        PlanningResult
	Warnings        []CalculationWarning
	ComputedAt      time.Time
}
