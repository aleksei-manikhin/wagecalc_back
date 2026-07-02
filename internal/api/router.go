package api

import "net/http"

type CalculationWriteHandler interface {
	Evaluate(w http.ResponseWriter, r *http.Request)
	Create(w http.ResponseWriter, r *http.Request)
	Update(w http.ResponseWriter, r *http.Request)
}

type CalculationReadHandler interface {
	List(w http.ResponseWriter, r *http.Request)
	GetByID(w http.ResponseWriter, r *http.Request)
	Delete(w http.ResponseWriter, r *http.Request)
}

type ExportHandler interface {
	ExportCalculation(w http.ResponseWriter, r *http.Request)
}

type RouterDeps struct {
	CalculationWrite CalculationWriteHandler
	CalculationRead  CalculationReadHandler
	Export           ExportHandler
}

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	mux.HandleFunc("POST /api/v1/calculations/evaluate", deps.CalculationWrite.Evaluate)
	mux.HandleFunc("POST /api/v1/calculations", deps.CalculationWrite.Create)
	mux.HandleFunc("GET /api/v1/calculations", deps.CalculationRead.List)

	mux.HandleFunc("GET /api/v1/calculations/{id}", deps.CalculationRead.GetByID)
	mux.HandleFunc("PUT /api/v1/calculations/{id}", deps.CalculationWrite.Update)
	mux.HandleFunc("DELETE /api/v1/calculations/{id}", deps.CalculationRead.Delete)

	mux.HandleFunc("GET /api/v1/calculations/{id}/export", deps.Export.ExportCalculation)

	return mux
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
