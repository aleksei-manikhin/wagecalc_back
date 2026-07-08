package httpapi

import (
	"context"
	"net/http"
	"strings"

	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/domain"
	"lab.qoollo.com/practice/2026/wagecalc/wagecalc-backend/internal/repository"
)

type CalculationReadService interface {
	ListCalculations(ctx context.Context, filter repository.CalculationListFilter) ([]domain.CalculationSummary, error)
	GetCalculation(ctx context.Context, id string) (domain.Calculation, error)
	DeleteCalculation(ctx context.Context, id string) error
}

type CalculationReadHandler struct {
	service CalculationReadService
}

func NewCalculationReadHandler(service CalculationReadService) *CalculationReadHandler {
	return &CalculationReadHandler{
		service: service,
	}
}

func (h *CalculationReadHandler) List(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if h == nil || h.service == nil {
		writeInternalError(w)
		return
	}

	summaries, err := h.service.ListCalculations(r.Context(), repository.CalculationListFilter{})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, calculationListToDTO(summaries))
}

func (h *CalculationReadHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if h == nil || h.service == nil {
		writeInternalError(w)
		return
	}

	id, ok := calculationIDFromRequest(w, r)
	if !ok {
		return
	}

	calculation, err := h.service.GetCalculation(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, calculationDetailsToDTO(calculation))
}

func (h *CalculationReadHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodDelete) {
		return
	}

	if h == nil || h.service == nil {
		writeInternalError(w)
		return
	}

	id, ok := calculationIDFromRequest(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteCalculation(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}

	writeNoContent(w)
}

func calculationIDFromRequest(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, newAPIError(http.StatusBadRequest, codeInvalidRequest, "calculation id is required", "id", nil))
		return "", false
	}
	return id, true
}
