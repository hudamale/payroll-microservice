package payroll

type Payroll struct {
	ID          int     `json:"id"`
	EmployeeID  int     `json:"employee_id"`
	GrossSalary float64 `json:"gross_salary"`
	Tax         float64 `json:"tax"`
	NetSalary   float64 `json:"net_salary"`
	Period      string  `json:"period"`     // o time.Time
	CreatedAt   string  `json:"created_at"` // o time.Time
}
