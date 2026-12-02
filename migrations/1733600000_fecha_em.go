package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Horário em que o pedido fecha sozinho (opcional).
func init() {
	m.Register(func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.Add(&core.DateField{Name: "fecha_em"})
		return app.Save(pedidos)
	}, func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		pedidos.Fields.RemoveByName("fecha_em")
		return app.Save(pedidos)
	})
}
