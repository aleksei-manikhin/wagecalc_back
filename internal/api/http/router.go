package httpapi

import (
	"log/slog"
	"net/http"
)

type CalculationService interface {
	CalculationWriteService
	CalculationReadService
}

type RouterDeps struct {
	CalculationService CalculationService
	Logger             *slog.Logger
}

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()

	writeHandler := NewCalculationWriteHandler(deps.CalculationService)
	readHandler := NewCalculationReadHandler(deps.CalculationService)

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/v1/calculations", calculationsHandler(writeHandler, readHandler))
	mux.HandleFunc("/api/v1/calculations/{id}", calculationByIDHandler(readHandler))
	mux.HandleFunc("/", notFoundHandler)

	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}
	handler := JSONHeaders(mux)
	handler = Recovery(logger, handler)
	handler = RequestLogger(logger, handler)
	handler = RequestID(handler)
	handler = CORS(handler)

	return handler
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func calculationsHandler(writeHandler *CalculationWriteHandler, readHandler *CalculationReadHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			writeHandler.Create(w, r)
		case http.MethodGet:
			readHandler.List(w, r)
		default:
			writeMethodNotAllowed(w, "GET, POST")
		}
	}
}

func calculationByIDHandler(readHandler *CalculationReadHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			readHandler.GetByID(w, r)
		case http.MethodDelete:
			readHandler.Delete(w, r)
		default:
			writeMethodNotAllowed(w, "GET, DELETE")
		}
	}
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	writeError(w, newAPIError(http.StatusNotFound, codeNotFound, "not found", "", nil))
}
