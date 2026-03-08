-- Crear base de datos
CREATE DATABASE IF NOT EXISTS payroll_microservice;

USE payroll_microservice;

-- Tabla empleados
CREATE TABLE IF NOT EXISTS employees (
    id INT AUTO_INCREMENT PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE,
    base_salary DECIMAL(12,2) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Tabla payroll
CREATE TABLE IF NOT EXISTS payrolls (
    id INT AUTO_INCREMENT PRIMARY KEY,
    employee_id INT NOT NULL,
    gross_salary DECIMAL(12,2) NOT NULL,
    tax DECIMAL(12,2) NOT NULL,
    net_salary DECIMAL(12,2) NOT NULL,
    period DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_employee
        FOREIGN KEY (employee_id)
        REFERENCES employees(id)
        ON DELETE CASCADE
);

-- Datos de prueba
INSERT INTO employees (first_name, last_name, email, base_salary)
VALUES
('Juan','Perez','juan@empresa.com',1200000),
('Maria','Gonzalez','maria@empresa.com',950000),
('Carlos','Ramirez','carlos@empresa.com',1100000);

-- Ejemplo de cálculo de payroll
INSERT INTO payrolls (employee_id, gross_salary, tax, net_salary, period)
VALUES
(1,1200000,144000,1056000,'2026-03-01'),
(2,950000,114000,836000,'2026-03-01');