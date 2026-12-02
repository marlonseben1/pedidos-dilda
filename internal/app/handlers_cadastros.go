package app

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"pedidos-dilda/internal/formato"
)

// ---------- produtos ----------

func (a *App) listarProdutos(e *core.RequestEvent) error {
	return a.render(e, "produtos.html", "Produtos", "produtos", map[string]any{
		"Categorias":      agruparCategorias(a.catalogo(true)),
		"CategoriasNomes": a.categoriasExistentes(),
	})
}

func (a *App) criarProduto(e *core.RequestEvent) error {
	f := e.Request.FormValue
	nome := strings.TrimSpace(f("nome"))
	preco, err := formato.ParsePreco(f("preco"))
	if err != nil {
		return erro(e, "/produtos", err.Error())
	}
	if nome == "" {
		return erro(e, "/produtos", "Informe o nome do produto.")
	}
	err = a.pb.RunInTransaction(func(tx core.App) error {
		col, err := tx.FindCollectionByNameOrId("produtos")
		if err != nil {
			return err
		}
		p := core.NewRecord(col)
		p.Set("nome", nome)
		p.Set("categoria", strings.TrimSpace(f("categoria")))
		p.Set("preco", preco)
		p.Set("ativo", true)
		if err := tx.Save(p); err != nil {
			return err
		}
		vcol, err := tx.FindCollectionByNameOrId("variacoes")
		if err != nil {
			return err
		}
		for _, linha := range strings.Split(f("variacoes"), "\n") {
			linha = strings.TrimSpace(linha)
			if linha == "" {
				continue
			}
			v := core.NewRecord(vcol)
			v.Set("produto", p.Id)
			v.Set("nome", linha)
			v.Set("ativo", true)
			if err := tx.Save(v); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return erro(e, "/produtos", "Não deu para salvar: "+err.Error())
	}
	return ok(e, "/produtos", nome+" cadastrado.")
}

func (a *App) editarProdutoForm(e *core.RequestEvent) error {
	p, err := a.produto(e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("Produto não encontrado", nil)
	}
	return a.render(e, "produto.html", p.Nome, "produtos", map[string]any{
		"Produto": p, "CategoriasNomes": a.categoriasExistentes(),
	})
}

func (a *App) salvarProduto(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	destino := "/produtos/" + id
	r, err := a.pb.FindRecordById("produtos", id)
	if err != nil {
		return e.NotFoundError("", nil)
	}
	f := e.Request.FormValue
	preco, err := formato.ParsePreco(f("preco"))
	if err != nil {
		return erro(e, destino, err.Error())
	}
	r.Set("nome", strings.TrimSpace(f("nome")))
	r.Set("categoria", strings.TrimSpace(f("categoria")))
	r.Set("preco", preco)
	r.Set("ativo", f("ativo") != "")
	r.Set("em_falta", f("em_falta") != "")
	if err := a.pb.Save(r); err != nil {
		return erro(e, destino, "Não deu para salvar: "+err.Error())
	}
	return ok(e, destino, "Produto salvo.")
}

func (a *App) alternarFaltaProduto(e *core.RequestEvent) error {
	r, err := a.pb.FindRecordById("produtos", e.Request.PathValue("id"))
	if err != nil {
		return erroHtmx(e, "Produto não encontrado.")
	}
	r.Set("em_falta", !r.GetBool("em_falta"))
	if err := a.pb.Save(r); err != nil {
		return erroHtmx(e, err.Error())
	}
	return a.renderCard(e, r.Id)
}

func (a *App) renderCard(e *core.RequestEvent, produtoId string) error {
	p, err := a.produto(produtoId)
	if err != nil {
		return erroHtmx(e, "Produto não encontrado.")
	}
	return a.partial(e, "produto-card", p)
}

func (a *App) excluirProduto(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	r, err := a.pb.FindRecordById("produtos", id)
	if err != nil {
		return e.NotFoundError("", nil)
	}
	if usado(a, "produto", id) {
		return erro(e, "/produtos/"+id, "Esse produto já aparece em pedidos. Desmarque \"ativo\" em vez de excluir, assim o histórico continua certo.")
	}
	if err := a.pb.Delete(r); err != nil {
		return erro(e, "/produtos/"+id, err.Error())
	}
	return ok(e, "/produtos", "Produto excluído.")
}

func usado(a *App, campo, id string) bool {
	var n int
	_ = a.pb.DB().Select("count(*)").From("itens").Where(dbx.HashExp{campo: id}).Row(&n)
	return n > 0
}

func (a *App) criarVariacao(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	destino := "/produtos/" + id
	if _, err := a.pb.FindRecordById("produtos", id); err != nil {
		return e.NotFoundError("", nil)
	}
	nome := strings.TrimSpace(e.Request.FormValue("nome"))
	preco, err := formato.ParsePreco(e.Request.FormValue("preco"))
	if err != nil {
		return erro(e, destino, err.Error())
	}
	if nome == "" {
		return erro(e, destino, "Informe o nome do sabor/tipo.")
	}
	col, _ := a.pb.FindCollectionByNameOrId("variacoes")
	v := core.NewRecord(col)
	v.Set("produto", id)
	v.Set("nome", nome)
	v.Set("preco", preco)
	v.Set("ativo", true)
	if err := a.pb.Save(v); err != nil {
		return erro(e, destino, err.Error())
	}
	return ok(e, destino, nome+" adicionado.")
}

func (a *App) salvarVariacao(e *core.RequestEvent) error {
	v, err := a.pb.FindRecordById("variacoes", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("", nil)
	}
	destino := "/produtos/" + v.GetString("produto")
	f := e.Request.FormValue
	preco, err := formato.ParsePreco(f("preco"))
	if err != nil {
		return erro(e, destino, err.Error())
	}
	v.Set("nome", strings.TrimSpace(f("nome")))
	v.Set("preco", preco)
	v.Set("ativo", f("ativo") != "")
	v.Set("em_falta", f("em_falta") != "")
	if err := a.pb.Save(v); err != nil {
		return erro(e, destino, err.Error())
	}
	return ok(e, destino, "Salvo.")
}

func (a *App) alternarFaltaVariacao(e *core.RequestEvent) error {
	v, err := a.pb.FindRecordById("variacoes", e.Request.PathValue("id"))
	if err != nil {
		return erroHtmx(e, "Não encontrado.")
	}
	v.Set("em_falta", !v.GetBool("em_falta"))
	if err := a.pb.Save(v); err != nil {
		return erroHtmx(e, err.Error())
	}
	return a.renderCard(e, v.GetString("produto"))
}

func (a *App) excluirVariacao(e *core.RequestEvent) error {
	v, err := a.pb.FindRecordById("variacoes", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("", nil)
	}
	destino := "/produtos/" + v.GetString("produto")
	if usado(a, "variacao", v.Id) {
		return erro(e, destino, "Esse sabor já aparece em pedidos. Desmarque \"ativo\" em vez de excluir.")
	}
	if err := a.pb.Delete(v); err != nil {
		return erro(e, destino, err.Error())
	}
	return ok(e, destino, "Excluído.")
}

// ---------- pessoas ----------

func (a *App) listarPessoas(e *core.RequestEvent) error {
	return a.render(e, "pessoas.html", "Pessoas", "pessoas", nil)
}

func (a *App) preencherPessoa(r *core.Record, e *core.RequestEvent) {
	r.Set("nome", strings.TrimSpace(e.Request.FormValue("nome")))
	r.Set("pix_tipo", e.Request.FormValue("pix_tipo"))
	r.Set("pix_chave", strings.TrimSpace(e.Request.FormValue("pix_chave")))
}

func (a *App) criarPessoa(e *core.RequestEvent) error {
	col, _ := a.pb.FindCollectionByNameOrId("pessoas")
	r := core.NewRecord(col)
	a.preencherPessoa(r, e)
	if err := a.pb.Save(r); err != nil {
		return erro(e, "/pessoas", "Não deu para salvar (nome repetido?)")
	}
	return ok(e, "/pessoas", r.GetString("nome")+" cadastrado(a).")
}

func (a *App) salvarPessoa(e *core.RequestEvent) error {
	r, err := a.pb.FindRecordById("pessoas", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("", nil)
	}
	a.preencherPessoa(r, e)
	if err := a.pb.Save(r); err != nil {
		return erro(e, "/pessoas", "Não deu para salvar (nome repetido?)")
	}
	return ok(e, "/pessoas", "Dados de "+r.GetString("nome")+" salvos.")
}

// ---------- onboarding: primeira vez neste navegador ----------

func (a *App) bemVindoForm(e *core.RequestEvent) error {
	return a.render(e, "bem-vindo.html", "Bem-vindo", "", map[string]any{"Volta": voltaSegura(e.Request.URL.Query().Get("volta"))})
}

func (a *App) bemVindo(e *core.RequestEvent) error {
	f := e.Request.FormValue
	volta := voltaSegura(f("volta"))
	id := f("pessoa")
	if id == "" { // pessoa nova
		col, _ := a.pb.FindCollectionByNameOrId("pessoas")
		r := core.NewRecord(col)
		a.preencherPessoa(r, e)
		if r.GetString("nome") == "" {
			return erro(e, "/bem-vindo?volta="+url.QueryEscape(volta), "Digite seu nome.")
		}
		if err := a.pb.Save(r); err != nil {
			return erro(e, "/bem-vindo?volta="+url.QueryEscape(volta), "Esse nome já está cadastrado. Escolha ele na lista \"Já tenho cadastro\".")
		}
		id = r.Id
	} else if _, err := a.pb.FindRecordById("pessoas", id); err != nil {
		return erro(e, "/bem-vindo", "Pessoa não encontrada.")
	}
	a.definirCookiePessoa(e, id)
	return e.Redirect(http.StatusSeeOther, volta)
}

func (a *App) definirCookiePessoa(e *core.RequestEvent, id string) {
	e.SetCookie(&http.Cookie{Name: a.cookiePessoa(), Value: id, Path: "/", MaxAge: umAno, SameSite: http.SameSiteLaxMode})
}

// voltaSegura só aceita caminhos internos (evita redirecionar para outro site).
func voltaSegura(v string) string {
	if len(v) == 0 || v[0] != '/' || (len(v) > 1 && (v[1] == '/' || v[1] == '\\')) || strings.HasPrefix(v, "/bem-vindo") {
		return "/"
	}
	return v
}
