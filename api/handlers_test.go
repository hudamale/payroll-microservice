package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hudamale/payroll-microservice/internal/payroll"
)

func TestPayrollHandler(t *testing.T) {

	service := payroll.NewService()
	handler := NewPayrollHandler(service)

	body := []byte(`{"base_salary":1000,"bonus":200}`)

	req := httptest.NewRequest(http.MethodPost, "/payroll/calculate", bytes.NewBuffer(body))

	w := httptest.NewRecorder()

	handler.Calculate(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200 got %d", resp.StatusCode)
	}

}
