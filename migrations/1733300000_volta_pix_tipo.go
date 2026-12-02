package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// O tipo da chave Pix volta: é usado só por dentro, para montar o QR Code
// corretamente (ex.: celular precisa virar +55...). A chave fica como foi digitada.
func init() {
	m.Register(func(app core.App) error {
		pessoas, err := app.FindCollectionByNameOrId("pessoas")
		if err != nil {
			return err
		}
		if pessoas.Fields.GetByName("pix_tipo") == nil {
			pessoas.Fields.Add(&core.SelectField{Name: "pix_tipo", MaxSelect: 1, Values: []string{"cpf", "cnpj", "email", "telefone", "aleatoria"}})
		}
		return app.Save(pessoas)
	}, func(app core.App) error {
		pessoas, err := app.FindCollectionByNameOrId("pessoas")
		if err != nil {
			return err
		}
		pessoas.Fields.RemoveByName("pix_tipo")
		return app.Save(pessoas)
	})
}
