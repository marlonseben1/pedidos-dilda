package migrations

import (
	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Novo estado "quitado": fechado e todo mundo já pagou quem pagou a Dilda.
// "fechado" passa a significar "aguardando pagamento".
func init() {
	m.Register(func(app core.App) error {
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		f, ok := pedidos.Fields.GetByName("status").(*core.SelectField)
		if ok {
			f.Values = []string{"aberto", "fechado", "quitado"}
		}
		if err := app.Save(pedidos); err != nil {
			return err
		}
		// pedidos fechados em que ninguém deve mais nada viram "quitado"
		_, err = app.DB().NewQuery(`UPDATE pedidos SET status = 'quitado'
			WHERE status = 'fechado' AND pagador != '' AND NOT EXISTS (
				SELECT 1 FROM itens i WHERE i.pedido = pedidos.id AND i.pessoa != pedidos.pagador
				AND NOT EXISTS (SELECT 1 FROM pagamentos pg WHERE pg.pedido = pedidos.id AND pg.pessoa = i.pessoa))`).
			Bind(dbx.Params{}).Execute()
		return err
	}, func(app core.App) error {
		if _, err := app.DB().NewQuery("UPDATE pedidos SET status = 'fechado' WHERE status = 'quitado'").Execute(); err != nil {
			return err
		}
		pedidos, err := app.FindCollectionByNameOrId("pedidos")
		if err != nil {
			return err
		}
		if f, ok := pedidos.Fields.GetByName("status").(*core.SelectField); ok {
			f.Values = []string{"aberto", "fechado"}
		}
		return app.Save(pedidos)
	})
}
