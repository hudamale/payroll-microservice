package main

import (
	"log"
	"net/http"

	"github.com/hudamale/payroll-microservice/api"
	"github.com/hudamale/payroll-microservice/internal/payroll"
)

func main() {

	service := payroll.NewService()

	handler := api.NewPayrollHandler(service)

	http.HandleFunc("/payroll/calculate", handler.Calculate)

	log.Println("Server running on :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
