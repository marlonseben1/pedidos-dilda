package migrations

import (
	"crypto/rand"
	"math/big"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Pedidos passam a ser identificados por um código curto aleatório (campo "nome").
// Os pedidos existentes ("Pedido 1", "Tarde"...) recebem um código.
func init() {
	m.Register(func(app core.App) error {
		const alfabeto = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
		usados := map[string]bool{}
		recs, err := app.FindAllRecords("pedidos")
		if err != nil {
			return err
		}
		for _, r := range recs {
			var c string
			for c == "" || usados[c] {
				b := make([]byte, 6)
				for i := range b {
					k, _ := rand.Int(rand.Reader, big.NewInt(int64(len(alfabeto))))
					b[i] = alfabeto[k.Int64()]
				}
				c = string(b)
			}
			usados[c] = true
			r.Set("nome", c)
			if err := app.SaveNoValidate(r); err != nil {
				return err
			}
		}
		col, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		col.AddIndex("idx_pedidos_codigo", true, "nome", "nome != ''")
		return app.Save(col)
	}, nil)
}
