package pix

import (
	"strings"
	"testing"
)

func TestChave(t *testing.T) {
	casos := []struct{ tipo, digitada, esperada string }{
		{"telefone", "(48) 98888-7777", "+5548988887777"},
		{"telefone", "+55 48 98888-7777", "+5548988887777"},
		{"cpf", "123.456.789-00", "12345678900"},
		{"email", " Fulano@Empresa.com ", "fulano@empresa.com"},
		{"", "qualquer coisa", "qualquer coisa"},
	}
	for _, c := range casos {
		if got := Chave(c.tipo, c.digitada); got != c.esperada {
			t.Errorf("Chave(%q, %q) = %q, esperado %q", c.tipo, c.digitada, got, c.esperada)
		}
	}
}

func TestPayload(t *testing.T) {
	p := Payload("+5548999991234", "Márlon", "São Paulo", 3400)
	for _, trecho := range []string{"0014br.gov.bcb.pix", "0114+5548999991234", "540534.00", "5906MARLON", "6009SAO PAULO"} {
		if !strings.Contains(p, trecho) {
			t.Errorf("payload sem %q: %s", trecho, p)
		}
	}
	// o CRC no fim tem que bater com o resto do payload
	corpo, crc := p[:len(p)-4], p[len(p)-4:]
	if want := strings.ToUpper(hex4(crc16(corpo))); crc != want {
		t.Errorf("CRC %s, esperado %s", crc, want)
	}
}

func hex4(v uint16) string {
	const d = "0123456789ABCDEF"
	return string([]byte{d[v>>12&0xF], d[v>>8&0xF], d[v>>4&0xF], d[v&0xF]})
}
