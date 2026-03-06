package payroll

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) ProcessPayroll(baseSalary float64, bonus float64) Payroll {

	return CalculatePayroll(baseSalary, bonus)

}
