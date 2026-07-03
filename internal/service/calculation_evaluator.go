package service

import (
	"fmt"
	"time"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

type CalculationEvaluator struct {
	now func() time.Time
}

func NewCalculationEvaluator() *CalculationEvaluator {
	return &CalculationEvaluator{
		now: time.Now,
	}
}

func intPtr(value int) *int {
	return &value
}

func validateCalculationInput(input domain.CalculationInput) error {
	if err := input.Period.Validate(); err != nil {
		return err
	}
	if input.ProcedureType != domain.ProcedureTypeObtain && input.ProcedureType != domain.ProcedureTypeConfirm {
		return domain.NewDomainError(domain.ErrorInvalidProcedureType, "procedure_type", "procedure type must be OBTAIN or CONFIRM")
	}
	for _, employee := range input.Employees {
		if employee.EmployeeIndex <= 0 {
			return domain.NewDomainError(domain.ErrorInvalidEmployeeIndex, "employees.employee_index", "employee index must be greater than 0")
		}
	}
	return nil
}

func calculateLaborPayment(employee domain.EmployeePayroll, monthID int, monthMeta domain.MonthMeta) (domain.Money, *domain.CalculationWarning) {
	payroll := employee.Months[monthID]
	if payroll.GPH160.GetCents() > payroll.Total140.GetCents() {
		return domain.NewMoney(0), &domain.CalculationWarning{
			Code:          domain.WarningGPHGreaterThanTotal,
			Message:       "GPH amount is greater than total payroll; labor payment was treated as zero",
			EmployeeIndex: intPtr(employee.EmployeeIndex),
			MonthIndex:    intPtr(monthMeta.Index),
		}
	}
	return payroll.Total140.Sub(payroll.GPH160), nil
}

func evaluateMonth(monthID int, monthMeta domain.MonthMeta, employees []domain.EmployeePayroll) (domain.MonthlyResult, []domain.CalculationWarning, error) {
	warnings := make([]domain.CalculationWarning, 0)
	monthSum := domain.NewMoney(0)
	headcount := 0
	for _, employee := range employees {
		laborPayment, warning := calculateLaborPayment(employee, monthID, monthMeta)
		if warning != nil {
			warnings = append(warnings, *warning)
		}
		if laborPayment.IsPositive() {
			monthSum = monthSum.Add(laborPayment)
			headcount++
		}
	}
	monthAverage := domain.NewMoney(0)
	if headcount > 0 {
		var err error
		monthAverage, err = monthSum.DivInt(int64(headcount))
		if err != nil {
			return domain.MonthlyResult{}, nil, err
		}
	}
	return domain.MonthlyResult{
		Index:                    monthMeta.Index,
		MonthNumber:              monthMeta.MonthNumber,
		Sum:                      monthSum,
		Headcount:                headcount,
		Average:                  monthAverage,
		IncludedInQuarterAverage: monthSum.IsPositive(),
	}, warnings, nil
}

func evaluateMonths(input domain.CalculationInput) ([]domain.MonthlyResult, []domain.CalculationWarning, error) {
	monthsMeta := input.Period.Months()
	months := make([]domain.MonthlyResult, 0, domain.CountMonth)
	warnings := make([]domain.CalculationWarning, 0)
	for monthID, monthMeta := range monthsMeta {
		month, monthWarnings, err := evaluateMonth(monthID, monthMeta, input.Employees)
		if err != nil {
			return nil, nil, err
		}
		months = append(months, month)
		warnings = append(warnings, monthWarnings...)
	}
	return months, warnings, nil
}

func formatDeltaPercent(delta domain.Money, threshold domain.Money) *string {
	if threshold.GetCents() <= 0 {
		return nil
	}

	value := float64(delta.GetCents()) / float64(threshold.GetCents()) * 100
	formatted := fmt.Sprintf("%.2f", value)

	return &formatted
}

func buildQuarterResult(months []domain.MonthlyResult) (domain.QuarterResult, error) {

}

func (e *CalculationEvaluator) Evaluate(input domain.CalculationInput) (domain.CalculationResult, error) {
	if err := validateCalculationInput(input); err != nil {
		return domain.CalculationResult{}, err
	}
	months, warnings, err := evaluateMonths(input)
	if err != nil {
		return domain.CalculationResult{}, err
	}

	quarter, err := buildQuarterResult(months)
	if err != nil {
		return domain.CalculationResult{}, err
	}

	threshold := input.Threshold.Resolve()
	comparison := buildComparisonResult(quarter.Average, threshold)
	planning := buildPlanningResult(comparison, months)

	return domain.CalculationResult{
		Period:          input.Period,
		ThresholdPeriod: input.Period.PreviousQuarter(),
		Months:          months,
		Quarter:         quarter,
		Threshold:       threshold,
		Comparison:      comparison,
		Planning:        planning,
		Warnings:        warnings,
		ComputedAt:      e.now(),
	}, nil
}
