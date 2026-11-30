package productdomain

import "testing"

func TestNormalizeTitleColor(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		valid bool
	}{
		{name: "empty inherits theme", input: "  ", want: "", valid: true},
		{name: "short hex normalized", input: " #a1F ", want: "#A1F", valid: true},
		{name: "full hex normalized", input: "#a1b2c3", want: "#A1B2C3", valid: true},
		{name: "missing hash", input: "a1b2c3", valid: false},
		{name: "unsupported color name", input: "red", valid: false},
		{name: "invalid hex digit", input: "#12xx00", valid: false},
		{name: "alpha channel is unsupported", input: "#11223344", valid: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, valid := NormalizeTitleColor(test.input)
			if valid != test.valid || got != test.want {
				t.Fatalf("NormalizeTitleColor(%q) = (%q, %v), want (%q, %v)", test.input, got, valid, test.want, test.valid)
			}
		})
	}
}
