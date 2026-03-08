# Payroll Processing Microservice

Payroll processing microservice built in Go that calculates employee salaries, tax deductions, and net pay.  

This project demonstrates backend development using **Golang**, **REST APIs**, and **Hexagonal Architecture** principles.

---

## Features

* Employee payroll calculation
* Automatic tax deduction
* Net salary calculation
* REST API endpoints
* Clean and modular architecture

---

## Tech Stack

* Go (Golang)
* REST API
* MySQL
* JSON

---

## Project Structure

Create a database for the service and import the schema:

CREATE DATABASE payroll_db;

USE payroll_db;

CREATE TABLE payrolls (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id INT NOT NULL,
    gross_salary DECIMAL(12,2) NOT NULL,
    tax DECIMAL(12,2) NOT NULL,
    net_salary DECIMAL(12,2) NOT NULL,
    period DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

Connect the service in pkg/database/mysql.go:

func Connect() *sql.DB {
    db, err := sql.Open("mysql", "root:password@tcp(localhost:3306)/payroll_db")
    if err != nil {
        panic(err)
    }
    return db
}
API Endpoints
Method	Endpoint	Description
GET	/payroll/list	List all payrolls
GET	/payroll/get?id={id}	Get payroll by ID
POST	/payroll/create	Create a new payroll
POST	/payroll/calculate	Calculate payroll (no save)
DELETE	/payroll/delete?id={id}	Delete payroll by ID
1. List Payrolls

Request:

curl -X GET http://localhost:8080/payroll/list

Response:

[
  {
    "id": 1,
    "employee_id": 1,
    "gross_salary": 1350000,
    "tax": 162000,
    "net_salary": 1188000,
    "period": "2026-03-01",
    "created_at": "2026-03-08T10:30:00Z"
  }
]
2. Get Payroll by ID

Request:

curl -X GET "http://localhost:8080/payroll/get?id=1"

Response:

{
  "id": 1,
  "employee_id": 1,
  "gross_salary": 1350000,
  "tax": 162000,
  "net_salary": 1188000,
  "period": "2026-03-01",
  "created_at": "2026-03-08T10:30:00Z"
}
3. Create Payroll

Request:

curl -X POST http://localhost:8080/payroll/create \
-H "Content-Type: application/json" \
-d '{
  "employee_id": 1,
  "gross_salary": 1350000,
  "tax": 162000,
  "net_salary": 1188000,
  "period": "2026-03-01"
}'

Response:

{
  "id": 2,
  "employee_id": 1,
  "gross_salary": 1350000,
  "tax": 162000,
  "net_salary": 1188000,
  "period": "2026-03-01",
  "created_at": "2026-03-08T10:45:00Z"
}
4. Calculate Payroll (No Save)

Request:

curl -X POST http://localhost:8080/payroll/calculate \
-H "Content-Type: application/json" \
-d '{
  "employee_id": 1,
  "base_salary": 1200000,
  "bonus": 150000
}'

Response:

{
  "gross_salary": 1350000,
  "tax": 162000,
  "net_salary": 1188000
}
5. Delete Payroll

Request:

curl -X DELETE "http://localhost:8080/payroll/delete?id=2"

Response:

HTTP 204 No Content
Run the Project

Clone the repository:

git clone https://github.com/your-user/payroll-processing-microservice
cd payroll-processing-microservice

Run the server:

go run cmd/server/main.go

Server runs on:

http://localhost:8080
Testing

Run all tests:

go test ./... -cover

Generate a coverage report:

go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
Postman Collection

You can import the following JSON into Postman to have all endpoints ready:

{
  "info": {
    "name": "Payroll Microservice",
    "_postman_id": "12345678-abcd-efgh-ijkl-9876543210ab",
    "description": "Collection for Payroll Microservice API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "List Payrolls",
      "request": {
        "method": "GET",
        "url": {
          "raw": "http://localhost:8080/payroll/list",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["payroll","list"]
        }
      }
    },
    {
      "name": "Get Payroll",
      "request": {
        "method": "GET",
        "url": {
          "raw": "http://localhost:8080/payroll/get?id=1",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["payroll","get"],
          "query":[{"key":"id","value":"1"}]
        }
      }
    },
    {
      "name": "Create Payroll",
      "request": {
        "method": "POST",
        "header":[{"key":"Content-Type","value":"application/json"}],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"employee_id\": 1,\n  \"gross_salary\": 1350000,\n  \"tax\": 162000,\n  \"net_salary\": 1188000,\n  \"period\": \"2026-03-01\"\n}"
        },
        "url": {"raw": "http://localhost:8080/payroll/create","protocol":"http","host":["localhost"],"port":"8080","path":["payroll","create"]}
      }
    },
    {
      "name": "Calculate Payroll",
      "request": {
        "method": "POST",
        "header":[{"key":"Content-Type","value":"application/json"}],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"employee_id\": 1,\n  \"base_salary\": 1200000,\n  \"bonus\": 150000\n}"
        },
        "url": {"raw": "http://localhost:8080/payroll/calculate","protocol":"http","host":["localhost"],"port":"8080","path":["payroll","calculate"]}
      }
    },
    {
      "name": "Delete Payroll",
      "request": {
        "method": "DELETE",
        "url": {
          "raw": "http://localhost:8080/payroll/delete?id=2",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["payroll","delete"],
          "query":[{"key":"id","value":"2"}]
        }
      }
    }
  ]
}