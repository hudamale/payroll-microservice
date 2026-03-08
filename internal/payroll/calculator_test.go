package payroll

import "testing"

func TestCalculatePayroll(t *testing.T) {

	tests := []struct {
		name    string
		gross   float64
		wantTax float64
		wantNet float64
	}{
		{"basic salary", 1000, 120, 880},
		{"higher salary", 1500, 180, 1320},
		{"zero salary", 0, 0, 0},
	}

	for _, tt := range tests {
		tax, net := CalculatePayroll(tt.gross)
		if tax != tt.wantTax || net != tt.wantNet {
			t.Errorf("%s: expected tax %.2f net %.2f, got tax %.2f net %.2f",
				tt.name, tt.wantTax, tt.wantNet, tax, net)
		}
	}
}
