package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func centavos(f float64) int { return int(math.Round(f * 100)) }

func itoa(i int) string { return strconv.Itoa(i) }

func firstN(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// brl formata centavos como "R$ 1.234,56".
func brl(c int) string {
	neg := c < 0
	if neg {
		c = -c
	}
	reais := strconv.Itoa(c / 100)
	var b strings.Builder
	for i, d := range reais {
		if i > 0 && (len(reais)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	s := "R$ " + b.String() + "," + pad2(c%100)
	if neg {
		s = "-" + s
	}
	return s
}

// decimal formata centavos como "6,00" (para planilhas e campos de formulário).
func decimal(c int) string { return strconv.Itoa(c/100) + "," + pad2(c%100) }

func pad2(i int) string {
	if i < 10 {
		return "0" + strconv.Itoa(i)
	}
	return strconv.Itoa(i)
}

// parsePreco aceita "6", "6,00", "6.5", "R$ 1.234,56".
func parsePreco(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "R$"))
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, nil
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.ReplaceAll(s, ",", ".")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f < 0 {
		return 0, errors.New("preço inválido: use algo como 6,00")
	}
	return math.Round(f*100) / 100, nil
}

var diasSemana = []string{"domingo", "segunda", "terça", "quarta", "quinta", "sexta", "sábado"}

func dataBR(t time.Time) string    { return t.Format("02/01/2006") }
func diaSemana(t time.Time) string { return diasSemana[t.Weekday()] }

// semAcento remove acentos e deixa só ASCII imprimível (exigência do BR Code do Pix).
func semAcento(s string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if r < 32 || r > 126 {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func soDigitos(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
