package catalog

import "testing"

func TestIsValid(t *testing.T) {
	tests := []struct {
		name    string
		product Product
		want    bool
	}{
		{"valid product", Product{Name: "Miband", Price: 189.90, Stock: 5}, true},
		{"without name", Product{Name: "", Price: 189.90, Stock: 5}, false},
		{"zero price", Product{Name: "Miband", Price: 0, Stock: 5}, false},
		{"negative stock", Product{Name: "Miband", Price: 189.90, Stock: -5}, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.product.IsValid()

			if got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}
