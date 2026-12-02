package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// - pedidos ganham "nome" (às vezes são 2 pedidos no mesmo dia)
// - chave Pix vira texto livre: some o campo pix_tipo
func init() {
	m.Register(func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.Add(&core.TextField{Name: "nome", Max: 60})
		if err := app.Save(pedidos); err != nil {
			return err
		}

		// numera os pedidos que já existem: "Pedido 1", "Pedido 2"... dentro de cada dia
		_, err = app.DB().NewQuery(`UPDATE pedidos SET nome = 'Pedido ' || (
			SELECT COUNT(*) FROM pedidos p2
			WHERE substr(p2.data,1,10) = substr(pedidos.data,1,10) AND p2.created <= pedidos.created
		) WHERE nome = ''`).Execute()
		if err != nil {
			return err
		}

		pessoas, err := app.FindCollectionByNameOrId("pessoas")
		if err != nil {
			return err
		}
		pessoas.Fields.RemoveByName("pix_tipo")
		return app.Save(pessoas)
	}, func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.RemoveByName("nome")
		if err := app.Save(pedidos); err != nil {
			return err
		}
		pessoas, err := app.FindCollectionByNameOrId("pessoas")
		if err != nil {
			return err
		}
		pessoas.Fields.Add(&core.SelectField{Name: "pix_tipo", MaxSelect: 1, Values: []string{"cpf", "cnpj", "email", "telefone", "aleatoria"}})
		return app.Save(pessoas)
	})
}
