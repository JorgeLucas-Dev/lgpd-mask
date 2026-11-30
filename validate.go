package lgpdmask

import "strings"

// onlyDigits returns s without any non-digit rune.
func onlyDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= '0' && c <= '9' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// onlyAlnumUpper returns s without separators, upper-cased.
func onlyAlnumUpper(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9', c >= 'A' && c <= 'Z':
			b.WriteByte(c)
		case c >= 'a' && c <= 'z':
			b.WriteByte(c - 'a' + 'A')
		}
	}
	return b.String()
}

func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}

// ValidCPF reports whether s (formatted or not) is a valid CPF.
func ValidCPF(s string) bool {
	d := onlyDigits(s)
	if len(d) != 11 || allSame(d) {
		return false
	}
	for pos := 9; pos <= 10; pos++ {
		sum := 0
		for i := 0; i < pos; i++ {
			sum += int(d[i]-'0') * (pos + 1 - i)
		}
		dv := (sum * 10) % 11
		if dv == 10 {
			dv = 0
		}
		if dv != int(d[pos]-'0') {
			return false
		}
	}
	return true
}

// ValidCNPJ reports whether s (formatted or not) is a valid CNPJ. It accepts
// both the numeric format and the alphanumeric format adopted by the Receita
// Federal from July 2026, where the first 12 characters may be letters and
// the two check digits stay numeric.
func ValidCNPJ(s string) bool {
	c := onlyAlnumUpper(s)
	if len(c) != 14 || allSame(c) {
		return false
	}
	for i := 12; i < 14; i++ {
		if c[i] < '0' || c[i] > '9' {
			return false
		}
	}
	w1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	w2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	return cnpjDV(c[:12], w1) == int(c[12]-'0') && cnpjDV(c[:13], w2) == int(c[13]-'0')
}

func cnpjDV(base string, weights []int) int {
	sum := 0
	for i := 0; i < len(base); i++ {
		// Value of a character is its ASCII code minus 48: '0'..'9' -> 0..9,
		// 'A'..'Z' -> 17..42, as defined for the alphanumeric CNPJ.
		sum += int(base[i]-'0') * weights[i]
	}
	r := sum % 11
	if r < 2 {
		return 0
	}
	return 11 - r
}

// ValidLuhn reports whether the digits of s pass the Luhn check used by
// payment card numbers (13 to 19 digits).
func ValidLuhn(s string) bool {
	d := onlyDigits(s)
	if len(d) < 13 || len(d) > 19 || allSame(d) {
		return false
	}
	sum := 0
	double := false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if double {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		double = !double
	}
	return sum%10 == 0
}
