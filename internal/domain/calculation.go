package domain

import "time"

const EngineVersion = "salary-criterion-v1"

type ProcedureType string

const (
	ProcedureTypeObtain  ProcedureType = "OBTAIN"
	ProcedureTypeConfirm ProcedureType = "CONFIRM"
)

type MonthPayroll struct {
	Total140 Money
	GPH160   Money
}

type EmployeePayroll struct {
	EmployeeIndex int
	Months        [3]MonthPayroll
}

type CalculationInput struct {
	OrgName       string
	Title         string
	Period        Period
	ProcedureType ProcedureType
	Threshold     Threshold
	Employees     []EmployeePayroll
}

type Calculation struct {
	ID            string
	Input         CalculationInput
	Result        CalculationResult
	EngineVersion string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CalculationSummary struct {
	ID             string
	OrgName        string
	Title          string
	Period         Period
	ProcedureType  ProcedureType
	CheckedAt      time.Time
	QuarterAverage Money
	Verdict        Verdict
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
