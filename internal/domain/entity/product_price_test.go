package entity

import "testing"

func TestDiscountSalePrice(t *testing.T) {
	for _, tc := range []struct {
		percent     string
		price, want int64
	}{
		{"0", 150000, 150000},
		{"12.50", 150000, 131250},
		{" 1.5 ", 250000, 246250},
		{"50", 101, 51},
		{"50", 100, 50},
		{"100", 150000, 0},
		{"0.01", MaxRupiah, 9006298534815517},
	} {
		t.Run(tc.percent, func(t *testing.T) {
			discount, err := ParseDiscount(tc.percent)
			if err != nil {
				t.Fatal(err)
			}
			if got := discount.SalePrice(tc.price); got != tc.want {
				t.Errorf("SalePrice(%d) = %d; want %d", tc.price, got, tc.want)
			}
		})
	}
}

func TestDiscountValidation(t *testing.T) {
	for _, value := range []string{"", "-1", "100.01", "101", "7.125", "NaN", "10%", "1e1", "[10]"} {
		t.Run(value, func(t *testing.T) {
			if _, err := ParseDiscount(value); err == nil {
				t.Errorf("accepted invalid discount %q", value)
			}
		})
	}
}
