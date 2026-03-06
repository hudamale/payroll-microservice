package payroll

import "testing"

func TestCalculatePayroll_Table(t *testing.T) {

	tests := []struct {
		name        string
		baseSalary  float64
		bonus       float64
		expectedNet float64
	}{
		{"basic salary", 1000, 0, 900},
		{"salary with bonus", 1000, 200, 1080},
		{"zero salary", 0, 0, 0},
	}

	for _, tt := range tests {

		result := CalculatePayroll(tt.baseSalary, tt.bonus)

		if result.NetSalary != tt.expectedNet {
			t.Errorf("%s: expected %.2f got %.2f",
				tt.name,
				tt.expectedNet,
				result.NetSalary,
			)
		}

	}
}
