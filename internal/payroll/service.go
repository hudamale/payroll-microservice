package payroll

import (
	"database/sql"
	"fmt"
)

// Service maneja la lógica de nómina con MySQL
type Service struct {
	db *sql.DB
}

// NewService crea un nuevo servicio con la conexión a la DB
func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// PayrollResult es el resultado del cálculo de nómina
type PayrollResult struct {
	GrossSalary float64 `json:"gross_salary"`
	Tax         float64 `json:"tax"`
	NetSalary   float64 `json:"net_salary"`
}

// ProcessPayroll calcula salario bruto, impuestos y neto
func (s *Service) ProcessPayroll(baseSalary float64, bonus float64) PayrollResult {
	gross := baseSalary + bonus
	tax := gross * 0.12
	net := gross - tax
	return PayrollResult{
		GrossSalary: gross,
		Tax:         tax,
		NetSalary:   net,
	}
}

// Create inserta un nuevo payroll en la DB y lo devuelve
func (s *Service) Create(employeeID int, grossSalary float64, period string) (*Payroll, error) {
	tax := grossSalary * 0.12
	net := grossSalary - tax

	res, err := s.db.Exec(`
		INSERT INTO payrolls(employee_id, gross_salary, tax, net_salary, period, created_at)
		VALUES (?, ?, ?, ?, ?, NOW())
	`, employeeID, grossSalary, tax, net, period)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.Get(int(id))
}

// List devuelve todos los payrolls de la DB
func (s *Service) List() ([]Payroll, error) {
	rows, err := s.db.Query(`
		SELECT id, employee_id, gross_salary, tax, net_salary, period, created_at
		FROM payrolls
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payrolls []Payroll
	for rows.Next() {
		var p Payroll
		if err := rows.Scan(
			&p.ID,
			&p.EmployeeID,
			&p.GrossSalary,
			&p.Tax,
			&p.NetSalary,
			&p.Period,
			&p.CreatedAt,
		); err != nil {
			return nil, err
		}
		payrolls = append(payrolls, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return payrolls, nil
}

// Get devuelve un payroll por su ID
func (s *Service) Get(id int) (*Payroll, error) {
	row := s.db.QueryRow(`
		SELECT id, employee_id, gross_salary, tax, net_salary, period, created_at
		FROM payrolls
		WHERE id = ?
	`, id)

	var p Payroll
	err := row.Scan(
		&p.ID,
		&p.EmployeeID,
		&p.GrossSalary,
		&p.Tax,
		&p.NetSalary,
		&p.Period,
		&p.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payroll not found")
		}
		return nil, err
	}

	return &p, nil
}

// Delete elimina un payroll por su ID
func (s *Service) Delete(id int) error {
	res, err := s.db.Exec(`DELETE FROM payrolls WHERE id = ?`, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("payroll not found")
	}

	return nil
}
