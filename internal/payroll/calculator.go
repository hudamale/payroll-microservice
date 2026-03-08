package payroll

// Calcula el impuesto y neto a partir de un sueldo bruto
func CalculatePayroll(grossSalary float64) (tax float64, net float64) {
	tax = grossSalary * 0.12 // ejemplo: 12% de impuesto
	net = grossSalary - tax
	return
}
