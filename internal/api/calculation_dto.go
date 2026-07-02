package api

type PeriodDTO struct {
	Year    int `json:"year"`
	Quarter int `json:"quarter"`
}

type ThresholdDTO struct {
	ValueRF     *string `json:"value_rf"`
	ValueRegion *string `json:"value_region"`
	RegionCode  *string `json:"region_code"`
}

type MonthPayrollDTO struct {
	Total140 string `json:"total_140"`
	GPH160   string `json:"gph_160"`
}

type EmployeePayrollDTO struct {
	EmployeeIndex int               `json:"employee_index"`
	Months        []MonthPayrollDTO `json:"months"`
}

type CalculationInputDTO struct {
	OrgRef        *string              `json:"org_ref,omitempty"`
	Period        PeriodDTO            `json:"period"`
	ProcedureType string               `json:"procedure_type"`
	Threshold     ThresholdDTO         `json:"threshold"`
	Employees     []EmployeePayrollDTO `json:"employees"`
}

type MonthlyResultDTO struct {
	Index                    int    `json:"index"`
	MonthNumber              int    `json:"month_number"`
	Sum                      string `json:"sum"`
	Headcount                int    `json:"headcount"`
	Average                  string `json:"average"`
	IncludedInQuarterAverage bool   `json:"included_in_quarter_average"`
}

type QuarterResultDTO struct {
	MonthsWithPayments int    `json:"months_with_payments"`
	Average            string `json:"average"`
}

type ThresholdResultDTO struct {
	ValueRF     *string `json:"value_rf"`
	ValueRegion *string `json:"value_region"`
	Used        *string `json:"used"`
	Source      string  `json:"source"`
}

type ComparisonDTO struct {
	CompanyAverage string  `json:"company_average"`
	Threshold      *string `json:"threshold"`
	Delta          *string `json:"delta"`
	DeltaPercent   *string `json:"delta_percent"`
	Verdict        string  `json:"verdict"`
}

type PlanningDTO struct {
	RaisePerEmployeePerMonth string `json:"raise_per_employee_per_month"`
	EstimatedExtraFund       string `json:"estimated_extra_fund"`
}

type WarningDTO struct {
	Code          string `json:"code"`
	Message       string `json:"message"`
	EmployeeIndex *int   `json:"employee_index,omitempty"`
	MonthIndex    *int   `json:"month_index,omitempty"`
}

type CalculationResultDTO struct {
	Period          PeriodDTO          `json:"period"`
	ThresholdPeriod PeriodDTO          `json:"threshold_period"`
	Months          []MonthlyResultDTO `json:"months"`
	Quarter         QuarterResultDTO   `json:"quarter"`
	Threshold       ThresholdResultDTO `json:"threshold"`
	Comparison      ComparisonDTO      `json:"comparison"`
	Planning        PlanningDTO        `json:"planning"`
	Warnings        []WarningDTO       `json:"warnings"`
	ComputedAt      string             `json:"computed_at"`
	EngineVersion   string             `json:"engine_version"`
}

type CalculationDetailsDTO struct {
	ID        string               `json:"id"`
	Input     CalculationInputDTO  `json:"input"`
	Result    CalculationResultDTO `json:"result"`
	CreatedAt string               `json:"created_at"`
	UpdatedAt string               `json:"updated_at"`
}

type CalculationSummaryDTO struct {
	ID             string    `json:"id"`
	OrgRef         *string   `json:"org_ref,omitempty"`
	Period         PeriodDTO `json:"period"`
	ProcedureType  string    `json:"procedure_type"`
	QuarterAverage string    `json:"quarter_average"`
	Verdict        string    `json:"verdict"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}
