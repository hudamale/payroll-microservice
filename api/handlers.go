package api

import (
	"encoding/json"
	"net/http"

	"github.com/hudamale/payroll-microservice/internal/payroll"
)

type PayrollHandler struct {
	service *payroll.Service
}

func NewPayrollHandler(service *payroll.Service) *PayrollHandler {
	return &PayrollHandler{service: service}
}

type PayrollRequest struct {
	BaseSalary float64 `json:"base_salary"`
	Bonus      float64 `json:"bonus"`
}

func (h *PayrollHandler) Calculate(w http.ResponseWriter, r *http.Request) {

	var req PayrollRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := h.service.ProcessPayroll(req.BaseSalary, req.Bonus)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
