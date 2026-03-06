package payroll

func CalculatePayroll(baseSalary float64, bonus float64) Payroll {

	total := baseSalary + bonus

	tax := total * 0.10

	net := total - tax

	return Payroll{
		BaseSalary: baseSalary,
		Bonus:      bonus,
		Tax:        tax,
		NetSalary:  net,
	}
}
