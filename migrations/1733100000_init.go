package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Cria as coleções e o catálogo inicial da Loja Dilda.
// As regras de API ficam nil (só superusuário), já que o acesso
// do pessoal é pelas páginas do próprio app, não pela API REST.
func init() {
	m.Register(func(app core.App) error {
		pessoas := core.NewBaseCollection("pessoas")
		pessoas.Fields.Add(
			&core.TextField{Name: "nome", Required: true, Max: 60},
			&core.SelectField{Name: "pix_tipo", MaxSelect: 1, Values: []string{"cpf", "cnpj", "email", "telefone", "aleatoria"}},
			&core.TextField{Name: "pix_chave", Max: 100},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		pessoas.AddIndex("idx_pessoas_nome", true, "nome COLLATE NOCASE", "")
		if err := app.Save(pessoas); err != nil {
			return err
		}

		produtos := core.NewBaseCollection("produtos")
		produtos.Fields.Add(
			&core.TextField{Name: "nome", Required: true, Max: 80},
			&core.TextField{Name: "categoria", Max: 40},
			&core.NumberField{Name: "preco", Min: ptr(0.0)},
			&core.BoolField{Name: "ativo"},
			&core.BoolField{Name: "em_falta"},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		if err := app.Save(produtos); err != nil {
			return err
		}

		variacoes := core.NewBaseCollection("variacoes")
		variacoes.Fields.Add(
			&core.RelationField{Name: "produto", Required: true, CollectionId: produtos.Id, MaxSelect: 1, CascadeDelete: true},
			&core.TextField{Name: "nome", Required: true, Max: 80},
			// 0 = usa o preço do produto
			&core.NumberField{Name: "preco", Min: ptr(0.0)},
			&core.BoolField{Name: "ativo"},
			&core.BoolField{Name: "em_falta"},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		if err := app.Save(variacoes); err != nil {
			return err
		}

		pedidos := core.NewBaseCollection("pedidos")
		pedidos.Fields.Add(
			&core.DateField{Name: "data", Required: true},
			&core.SelectField{Name: "status", Required: true, MaxSelect: 1, Values: []string{"aberto", "fechado"}},
			&core.RelationField{Name: "pagador", CollectionId: pessoas.Id, MaxSelect: 1},
			&core.TextField{Name: "obs", Max: 300},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		pedidos.AddIndex("idx_pedidos_data", false, "data", "")
		if err := app.Save(pedidos); err != nil {
			return err
		}

		itens := core.NewBaseCollection("itens")
		itens.Fields.Add(
			&core.RelationField{Name: "pedido", Required: true, CollectionId: pedidos.Id, MaxSelect: 1, CascadeDelete: true},
			&core.RelationField{Name: "pessoa", Required: true, CollectionId: pessoas.Id, MaxSelect: 1},
			&core.RelationField{Name: "produto", Required: true, CollectionId: produtos.Id, MaxSelect: 1},
			&core.RelationField{Name: "variacao", CollectionId: variacoes.Id, MaxSelect: 1},
			// cópia do nome e do preço no momento do pedido: o histórico
			// não muda se o catálogo for editado depois
			&core.TextField{Name: "descricao", Required: true, Max: 200},
			&core.NumberField{Name: "qtd", Required: true, OnlyInt: true, Min: ptr(1.0)},
			&core.NumberField{Name: "preco_unit", Min: ptr(0.0)},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		itens.AddIndex("idx_itens_pedido", false, "pedido", "")
		if err := app.Save(itens); err != nil {
			return err
		}

		pagamentos := core.NewBaseCollection("pagamentos")
		pagamentos.Fields.Add(
			&core.RelationField{Name: "pedido", Required: true, CollectionId: pedidos.Id, MaxSelect: 1, CascadeDelete: true},
			&core.RelationField{Name: "pessoa", Required: true, CollectionId: pessoas.Id, MaxSelect: 1, CascadeDelete: true},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		pagamentos.AddIndex("idx_pagamentos_unico", true, "pedido, pessoa", "")
		if err := app.Save(pagamentos); err != nil {
			return err
		}

		return seedCatalogo(app, produtos, variacoes)
	}, func(app core.App) error {
		for _, nome := range []string{"pagamentos", "itens", "pedidos", "variacoes", "produtos", "pessoas"} {
			c, err := app.FindCollectionByNameOrId(nome)
			if err != nil {
				continue
			}
			if err := app.Delete(c); err != nil {
				return err
			}
		}
		return nil
	})
}

type seedProduto struct {
	nome, categoria string
	preco           float64
	variacoes       []seedVariacao
}

type seedVariacao struct {
	nome  string
	preco float64 // 0 = herda do produto
}

func v(nomes ...string) []seedVariacao {
	out := make([]seedVariacao, len(nomes))
	for i, n := range nomes {
		out[i] = seedVariacao{nome: n}
	}
	return out
}

func seedCatalogo(app core.App, produtos, variacoes *core.Collection) error {
	catalogo := []seedProduto{
		{"Elev", "Bebidas", 6.00, v("Original", "Original sem açúcar", "Pink Lemonade", "Frutas Tropicais", "Coco com Açaí", "Morango com Açaí", "Maçã Verde")},
		{"Coca-Cola", "Bebidas", 6.00, []seedVariacao{{"Lata", 0}, {"600ml", 8.00}}},
		{"Risoles", "Salgados", 6.00, v("Frango", "Presunto e Queijo")},
		{"Pão de queijo", "Salgados", 4.00, nil},
		{"Croissant", "Doces", 9.30, v("Chocolate")},
		{"Cuca recheada", "Doces", 14.00, nil},
		{"Doce", "Doces", 3.00, v("Nutella")},
		{"Surpresa de morango", "Doces", 15.00, nil},
		{"Snickers", "Doces", 4.75, nil},
		{"Fini", "Doces", 1.20, nil},
	}

	for _, sp := range catalogo {
		p := core.NewRecord(produtos)
		p.Set("nome", sp.nome)
		p.Set("categoria", sp.categoria)
		p.Set("preco", sp.preco)
		p.Set("ativo", true)
		if err := app.Save(p); err != nil {
			return err
		}
		for _, sv := range sp.variacoes {
			r := core.NewRecord(variacoes)
			r.Set("produto", p.Id)
			r.Set("nome", sv.nome)
			r.Set("preco", sv.preco)
			r.Set("ativo", true)
			if err := app.Save(r); err != nil {
				return err
			}
		}
	}
	return nil
}

func ptr[T any](v T) *T { return &v }
