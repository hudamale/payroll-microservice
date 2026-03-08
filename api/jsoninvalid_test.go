package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hudamale/payroll-microservice/internal/payroll"
)

func TestInvalidJSON(t *testing.T) {

	service := payroll.NewService(nil)
	handler := NewPayrollHandler(service)

	req := httptest.NewRequest(http.MethodPost, "/payroll/calculate", bytes.NewBuffer([]byte(`invalid`)))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	handler.Calculate(w, req)

	if w.Result().StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", w.Result().StatusCode)
	}
}
