package payroll

type Payroll struct {
	EmployeeID int     `json:"employee_id"`
	BaseSalary float64 `json:"base_salary"`
	Bonus      float64 `json:"bonus"`
	Tax        float64 `json:"tax"`
	NetSalary  float64 `json:"net_salary"`
}
