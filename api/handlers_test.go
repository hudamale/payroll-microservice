package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hudamale/payroll-microservice/internal/payroll"
)

func TestPayrollHandler(t *testing.T) {

	service := payroll.NewService(nil)
	handler := NewPayrollHandler(service)

	body := []byte(`{"base_salary":1000,"bonus":200}`)

	req := httptest.NewRequest(http.MethodPost, "/payroll/calculate", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	handler.Calculate(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200 got %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)

	t.Log("response:", string(respBody))
}
