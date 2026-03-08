package main

import (
	"log"
	"net/http"

	"github.com/hudamale/payroll-microservice/api"
	"github.com/hudamale/payroll-microservice/internal/payroll"
	"github.com/hudamale/payroll-microservice/pkg/database"
)

func main() {

	db := database.Connect()

	service := payroll.NewService(db)
	handler := api.NewPayrollHandler(service)

	api.RegisterRoutes(handler)

	log.Println("Server running on :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
