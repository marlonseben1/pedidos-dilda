package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Guarda quem abriu o pedido: só essa pessoa pode fechar/reabrir.
func init() {
	m.Register(func(app core.App) error {
		pessoas, err := app.FindCollectionByNameOrId("pessoas")
		if err != nil {
			return err
		}
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.Add(&core.RelationField{Name: "criado_por", CollectionId: pessoas.Id, MaxSelect: 1})
		return app.Save(pedidos)
	}, func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.RemoveByName("criado_por")
		return app.Save(pedidos)
	})
}
