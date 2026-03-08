package api

import "net/http"

func RegisterRoutes(handler *PayrollHandler) {

	http.HandleFunc("/payroll", handler.CreatePayroll)
	http.HandleFunc("/payroll/list", handler.ListPayrolls)
	http.HandleFunc("/payroll/get", handler.GetPayroll)
	http.HandleFunc("/payroll/delete", handler.DeletePayroll)
}
