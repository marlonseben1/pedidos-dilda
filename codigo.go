package main

import (
	"crypto/rand"
	"math/big"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// sem 0/O, 1/I/L: fácil de ler e falar
const alfabetoCodigo = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

func codigoAleatorio(n int) string {
	b := make([]byte, n)
	for i := range b {
		k, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alfabetoCodigo))))
		b[i] = alfabetoCodigo[k.Int64()]
	}
	return string(b)
}

// novoCodigoPedido gera um código curto que ainda não existe, ex.: "K7Q2XB".
func novoCodigoPedido(app core.App) string {
	for {
		c := codigoAleatorio(6)
		var n int
		_ = app.DB().Select("count(*)").From("pedidos").Where(dbx.HashExp{"nome": c}).Row(&n)
		if n == 0 {
			return c
		}
	}
}
