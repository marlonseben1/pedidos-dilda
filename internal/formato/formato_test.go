package formato

import "testing"

func TestBRL(t *testing.T) {
	for c, want := range map[int]string{0: "R$ 0,00", 600: "R$ 6,00", 930: "R$ 9,30", 123456: "R$ 1.234,56"} {
		if got := BRL(c); got != want {
			t.Errorf("BRL(%d) = %q, esperado %q", c, got, want)
		}
	}
}

func TestParsePreco(t *testing.T) {
	for in, want := range map[string]float64{"6": 6, "6,00": 6, "4,75": 4.75, "9.3": 9.3, "R$ 1.234,56": 1234.56, "": 0} {
		got, err := ParsePreco(in)
		if err != nil || got != want {
			t.Errorf("ParsePreco(%q) = %v, %v; esperado %v", in, got, err, want)
		}
	}
	if _, err := ParsePreco("abc"); err == nil {
		t.Error("ParsePreco(\"abc\") deveria dar erro")
	}
}
