package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
)

type RosstatSalaryService interface {
	Get(ctx context.Context, period domain.Period) (domain.RosstatSalaryValue, error)
}

type RosstatSalaryHandler struct {
	service RosstatSalaryService
}

type RosstatSalaryThresholdDTO struct {
	ReportPeriod    PeriodDTO `json:"report_period"`
	ThresholdPeriod PeriodDTO `json:"threshold_period"`
	ValueRF         string    `json:"value_rf"`
	Source          string    `json:"source"`
	SourceFileURL   string    `json:"source_file_url"`
	FetchedAt       string    `json:"fetched_at"`
}

func NewRosstatSalaryHandler(service RosstatSalaryService) *RosstatSalaryHandler {
	return &RosstatSalaryHandler{
		service: service,
	}
}

func (h *RosstatSalaryHandler) GetThreshold(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if h == nil || h.service == nil {
		writeInternalError(w)
		return
	}
	reportPeriod, err := periodFromQuery(r)
	if err != nil {
		writeError(w, err)
		return
	}
	thresholdPeriod := reportPeriod.PreviousQuarter()

	value, err := h.service.Get(r.Context(), thresholdPeriod)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, RosstatSalaryThresholdDTO{
		ReportPeriod:    periodToDTO(reportPeriod),
		ThresholdPeriod: periodToDTO(thresholdPeriod),
		ValueRF:         value.Value.String(),
		Source:          "ROSSTAT",
		SourceFileURL:   value.SourceFileURL,
		FetchedAt:       timeToString(value.FetchedAt),
	})
}

func periodFromQuery(r *http.Request) (domain.Period, error) {
	query := r.URL.Query()
	year, err := strconv.Atoi(strings.TrimSpace(query.Get("year")))
	if err != nil {
		return domain.Period{}, newValidationError("year", "year must be an integer")
	}
	quarterValue, err := strconv.Atoi(strings.TrimSpace(query.Get("quarter")))
	if err != nil {
		return domain.Period{}, newValidationError("quarter", "quarter must be an integer")
	}
	period := domain.Period{
		Year:    year,
		Quarter: domain.Quarter(quarterValue),
	}
	if err := period.Validate(); err != nil {
		return domain.Period{}, err
	}
	return period, nil
}
