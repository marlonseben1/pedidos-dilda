// Package pix monta o "Pix copia e cola" (BR Code estático) usado no QR Code.
package pix

import (
	"fmt"
	"strings"

	"pedidos-dilda/internal/formato"
)

// Chave ajusta a chave (digitada livremente) ao formato que o QR Code exige.
// Não altera o cadastro, só o que vai dentro do QR.
func Chave(tipo, chave string) string {
	chave = strings.TrimSpace(chave)
	switch tipo {
	case "cpf", "cnpj":
		return formato.SoDigitos(chave)
	case "telefone":
		d := formato.SoDigitos(chave)
		if d == "" {
			return ""
		}
		if !strings.HasPrefix(d, "55") || len(d) <= 11 {
			d = "55" + d
		}
		return "+" + d
	case "email", "aleatoria":
		return strings.ToLower(chave)
	}
	return chave
}

func tlv(id, valor string) string { return fmt.Sprintf("%s%02d%s", id, len(valor), valor) }

// Payload gera o "Pix copia e cola" estático (BR Code) com o valor já preenchido.
func Payload(chave, nome, cidade string, valorC int) string {
	nome = strings.ToUpper(formato.Prefixo(strings.TrimSpace(formato.SemAcento(nome)), 25))
	if nome == "" {
		nome = "PEDIDOS DILDA"
	}
	cidade = strings.ToUpper(formato.Prefixo(strings.TrimSpace(formato.SemAcento(cidade)), 15))
	if cidade == "" {
		cidade = "BRASIL"
	}

	conta := tlv("00", "br.gov.bcb.pix") + tlv("01", chave)
	p := tlv("00", "01") +
		tlv("26", conta) +
		tlv("52", "0000") +
		tlv("53", "986") +
		tlv("54", fmt.Sprintf("%d.%02d", valorC/100, valorC%100)) +
		tlv("58", "BR") +
		tlv("59", nome) +
		tlv("60", cidade) +
		tlv("62", tlv("05", "***")) +
		"6304"
	return p + fmt.Sprintf("%04X", crc16(p))
}

// CRC16-CCITT (poly 0x1021, init 0xFFFF), como pede a especificação do Pix.
func crc16(s string) uint16 {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
