package lgpdmask

import "testing"

func TestValidCPF(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"529.982.247-25", true},
		{"52998224725", true},
		{"111.444.777-35", true},
		{"529.982.247-26", false}, // wrong check digit
		{"111.111.111-11", false}, // repeated digits
		{"123.456.789", false},    // too short
		{"", false},
	}
	for _, tt := range tests {
		if got := ValidCPF(tt.in); got != tt.want {
			t.Errorf("ValidCPF(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestValidCNPJ(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"11.222.333/0001-81", true},
		{"11222333000181", true},
		{"12.ABC.345/01DE-35", true}, // alphanumeric example published by the Receita Federal
		{"12abc34501de35", true},     // case-insensitive on validation
		{"11.222.333/0001-82", false},
		{"12.ABC.345/01DE-36", false},
		{"00.000.000/0000-00", false},
		{"12.ABC.345/01DE-3A", false}, // check digits must be numeric
	}
	for _, tt := range tests {
		if got := ValidCNPJ(tt.in); got != tt.want {
			t.Errorf("ValidCNPJ(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestValidLuhn(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"4111 1111 1111 1111", true},
		{"5555-5555-5555-4444", true},
		{"4111 1111 1111 1112", false},
		{"0000 0000 0000 0000", false},
		{"411111111111", false}, // 12 digits: too short for a card
	}
	for _, tt := range tests {
		if got := ValidLuhn(tt.in); got != tt.want {
			t.Errorf("ValidLuhn(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
