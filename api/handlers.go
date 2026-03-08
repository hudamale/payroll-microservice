package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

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
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	result := h.service.ProcessPayroll(req.BaseSalary, req.Bonus)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *PayrollHandler) CreatePayroll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EmployeeID int     `json:"employee_id"`
		Gross      float64 `json:"gross_salary"`
		Period     string  `json:"period"` // ejemplo: "2026-03-01"
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	payroll, err := h.service.Create(req.EmployeeID, req.Gross, req.Period)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payroll)
}

func (h *PayrollHandler) ListPayrolls(w http.ResponseWriter, r *http.Request) {

	payrolls, err := h.service.List()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payrolls)
}

func (h *PayrollHandler) GetPayroll(w http.ResponseWriter, r *http.Request) {

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	payroll, err := h.service.Get(id) // ahora Get devuelve (*Payroll, error)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "payroll not found", http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payroll)
}

func (h *PayrollHandler) DeletePayroll(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
