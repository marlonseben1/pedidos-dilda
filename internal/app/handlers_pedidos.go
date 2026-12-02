package app

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/skip2/go-qrcode"

	"pedidos-dilda/internal/formato"
)

func (a *App) hoje() time.Time {
	agora := time.Now().In(a.fuso)
	return time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, time.UTC)
}

func (a *App) home(e *core.RequestEvent) error {
	a.fecharVencidos()
	// filtro da tela inicial: ?ver=fechado | quitado (padrão: aberto)
	ver := e.Request.URL.Query().Get("ver")
	if ver != StatusFechado && ver != StatusQuitado {
		ver = StatusAberto
	}
	contagem := map[string]int{}
	var linhas []struct {
		Status string `db:"status"`
		N      int    `db:"n"`
	}
	_ = a.pb.DB().NewQuery("SELECT status, COUNT(*) AS n FROM pedidos GROUP BY status").All(&linhas)
	for _, l := range linhas {
		contagem[l.Status] = l.N
	}
	return a.render(e, "home.html", "Pedidos", "pedidos", map[string]any{
		"HoraPadrao": a.horaPadrao(),
		"Ver":        ver,
		"Contagem":   contagem,
		"Pedidos":    a.listarPedidos("p.status = '"+ver+"'", 60),
		"Hoje":       a.hoje().Format("2006-01-02"),
	})
}

func (a *App) definirEu(e *core.RequestEvent) error {
	if id := e.Request.FormValue("pessoa"); id != "" {
		a.definirCookiePessoa(e, id)
	}
	destino := "/"
	if ref, err := url.Parse(e.Request.Referer()); err == nil && strings.HasPrefix(ref.Path, "/") {
		destino = ref.Path
	}
	return e.Redirect(http.StatusSeeOther, destino)
}

func (a *App) criarPedido(e *core.RequestEvent) error {
	col, err := a.pb.FindCollectionByNameOrId("pedidos")
	if err != nil {
		return err
	}
	dia, err := time.Parse("2006-01-02", e.Request.FormValue("data"))
	if err != nil {
		dia = a.hoje()
	}
	r := core.NewRecord(col)
	// meio-dia UTC: a data não "pula" de dia por causa de fuso
	r.Set("data", dia.Add(12*time.Hour))
	r.Set("status", StatusAberto)
	r.Set("pagador", e.Request.FormValue("pagador"))
	r.Set("nome", novoCodigoPedido(a.pb))
	r.Set("criado_por", a.atualId(e))
	if t, ok := a.horarioFechamento(dia, e.Request.FormValue("fecha_as")); ok {
		r.Set("fecha_em", t.UTC())
	}
	if err := a.pb.Save(r); err != nil {
		return erro(e, "/", "Não deu para criar o pedido: "+err.Error())
	}
	return e.Redirect(http.StatusSeeOther, "/pedidos/"+r.Id)
}

// ---------- pedido estilo carrinho ----------

// LinhaCardapio é uma opção pedível: um produto sem sabores, ou um sabor.
type LinhaCardapio struct {
	ProdutoId, VariacaoId string
	Nome                  string
	PrecoC                int
	PrecoDiferente        bool
	Qtd                   int
	EmFalta               bool
}

type ProdutoCardapio struct {
	Nome        string
	PrecoC      int
	SemVariacao bool
	Linhas      []LinhaCardapio
}

type CategoriaCardapio struct {
	Nome     string
	Produtos []ProdutoCardapio
}

type CorpoView struct {
	Pedido     *PedidoView
	Categorias []CategoriaCardapio
	Para       Pessoa
	ParaQtd    int
	ParaTotalC int
}

// para: por quem os itens estão sendo pedidos (padrão: quem está usando).
func (a *App) para(e *core.RequestEvent) string {
	if p := e.Request.FormValue("para"); p != "" {
		return p
	}
	return a.atualId(e)
}

func (a *App) corpoView(pedidoId string, e *core.RequestEvent) (*CorpoView, error) {
	paraId := a.para(e)
	pv, err := a.pedidoView(pedidoId, a.atualId(e), paraId)
	if err != nil {
		return nil, err
	}
	cv := &CorpoView{Pedido: pv}
	for _, p := range pv.TodasPessoas {
		if p.Id == paraId {
			cv.Para = p
		}
	}

	// quantidades que "para" já tem neste pedido, por produto|variação
	qtd := map[string]int{}
	itens, _ := a.pb.FindRecordsByFilter("itens", "pedido = {:pe} && pessoa = {:ps}", "", 0, 0,
		dbx.Params{"pe": pedidoId, "ps": paraId})
	for _, it := range itens {
		qtd[it.GetString("produto")+"|"+it.GetString("variacao")] += it.GetInt("qtd")
		cv.ParaQtd += it.GetInt("qtd")
		cv.ParaTotalC += it.GetInt("qtd") * formato.Centavos(it.GetFloat("preco_unit"))
	}

	if !pv.Aberto() {
		return cv, nil
	}
	for _, cat := range agruparCategorias(a.catalogo(false)) {
		cc := CategoriaCardapio{Nome: cat.Nome}
		for _, p := range cat.Produtos {
			pc := ProdutoCardapio{Nome: p.Nome, PrecoC: p.PrecoC}
			ativas := p.VariacoesAtivas()
			if len(ativas) == 0 {
				pc.SemVariacao = true
				pc.Linhas = []LinhaCardapio{{ProdutoId: p.Id, Nome: p.Nome, PrecoC: p.PrecoC,
					Qtd: qtd[p.Id+"|"], EmFalta: p.EmFalta}}
			}
			for _, v := range ativas {
				pc.Linhas = append(pc.Linhas, LinhaCardapio{ProdutoId: p.Id, VariacaoId: v.Id, Nome: v.Nome,
					PrecoC: v.PrecoC, PrecoDiferente: v.PrecoC != p.PrecoC,
					Qtd: qtd[p.Id+"|"+v.Id], EmFalta: p.EmFalta || v.EmFalta})
			}
			cc.Produtos = append(cc.Produtos, pc)
		}
		cv.Categorias = append(cv.Categorias, cc)
	}
	return cv, nil
}

func (a *App) verPedido(e *core.RequestEvent) error {
	a.fecharVencidos()
	cv, err := a.corpoView(e.Request.PathValue("id"), e)
	if err != nil {
		return e.NotFoundError("Pedido não encontrado", nil)
	}
	titulo := "Pedido #" + cv.Pedido.Nome
	return a.render(e, "pedido.html", titulo, "pedidos", cv)
}

func (a *App) renderCorpo(e *core.RequestEvent, pedidoId string) error {
	cv, err := a.corpoView(pedidoId, e)
	if err != nil {
		return e.NotFoundError("Pedido não encontrado", nil)
	}
	return a.partial(e, "pedido-corpo", cv)
}

func (a *App) corpo(e *core.RequestEvent) error { return a.renderCorpo(e, e.Request.PathValue("id")) }

func (a *App) pedidoAberto(id string) (*core.Record, string) {
	a.fecharVencidos()
	rec, err := a.pb.FindRecordById("pedidos", id)
	if err != nil {
		return nil, "Pedido não encontrado"
	}
	if rec.GetString("status") != "aberto" {
		return nil, "Esse pedido já foi fechado. Reabra para alterar."
	}
	return rec, ""
}

// carrinho: + ou − de uma opção do cardápio para a pessoa "para".
func (a *App) carrinho(e *core.RequestEvent) error {
	pedidoId := e.Request.PathValue("id")
	if _, msg := a.pedidoAberto(pedidoId); msg != "" {
		return erroHtmx(e, msg)
	}
	f := e.Request.FormValue
	pessoaId := a.para(e)
	if _, err := a.pb.FindRecordById("pessoas", pessoaId); err != nil {
		return erroHtmx(e, "Escolha para quem é o pedido.")
	}
	prod, err := a.produto(f("produto"))
	if err != nil {
		return erroHtmx(e, "Produto não encontrado.")
	}
	varId := f("variacao")
	d, _ := strconv.Atoi(f("d"))

	existente, _ := a.pb.FindFirstRecordByFilter("itens",
		"pedido = {:pe} && pessoa = {:ps} && produto = {:pr} && variacao = {:v}",
		dbx.Params{"pe": pedidoId, "ps": pessoaId, "pr": prod.Id, "v": varId})

	if d < 0 {
		if existente == nil {
			return a.renderCorpo(e, pedidoId)
		}
		if existente.GetInt("qtd") <= 1 {
			err = a.pb.Delete(existente)
		} else {
			existente.Set("qtd", existente.GetInt("qtd")-1)
			err = a.pb.Save(existente)
		}
		if err != nil {
			return erroHtmx(e, err.Error())
		}
		return a.renderCorpo(e, pedidoId)
	}

	// adicionar: só se estiver disponível
	if !prod.Ativo || prod.EmFalta {
		return erroHtmx(e, prod.Nome+" está em falta.")
	}
	desc, preco := prod.Nome, prod.PrecoC
	if ativas := prod.VariacoesAtivas(); len(ativas) > 0 {
		var escolhida *Variacao
		for i := range ativas {
			if ativas[i].Id == varId {
				escolhida = &ativas[i]
			}
		}
		if escolhida == nil {
			return erroHtmx(e, "Escolha o sabor/tipo de "+prod.Nome+".")
		}
		if escolhida.EmFalta {
			return erroHtmx(e, prod.Nome+" "+escolhida.Nome+" está em falta.")
		}
		desc, preco = prod.Nome+" · "+escolhida.Nome, escolhida.PrecoC
	} else {
		varId = ""
	}

	if existente != nil {
		existente.Set("qtd", existente.GetInt("qtd")+1)
		err = a.pb.Save(existente)
	} else {
		col, _ := a.pb.FindCollectionByNameOrId("itens")
		r := core.NewRecord(col)
		r.Set("pedido", pedidoId)
		r.Set("pessoa", pessoaId)
		r.Set("produto", prod.Id)
		r.Set("variacao", varId)
		r.Set("descricao", desc)
		r.Set("qtd", 1)
		r.Set("preco_unit", float64(preco)/100)
		err = a.pb.Save(r)
	}
	if err != nil {
		return erroHtmx(e, err.Error())
	}
	e.Response.Header().Set("HX-Trigger", `{"ok":`+jsonString(desc+" adicionado. Já está no pedido, não precisa fazer mais nada!")+`}`)
	return a.renderCorpo(e, pedidoId)
}

func (a *App) alterarQtd(e *core.RequestEvent) error {
	it, err := a.pb.FindRecordById("itens", e.Request.PathValue("id"))
	if err != nil {
		return erroHtmx(e, "Item não encontrado.")
	}
	pedidoId := it.GetString("pedido")
	if _, msg := a.pedidoAberto(pedidoId); msg != "" {
		return erroHtmx(e, msg)
	}
	d, _ := strconv.Atoi(e.Request.URL.Query().Get("d"))
	nova := it.GetInt("qtd") + d
	if nova <= 0 {
		err = a.pb.Delete(it)
	} else {
		it.Set("qtd", nova)
		err = a.pb.Save(it)
	}
	if err != nil {
		return erroHtmx(e, err.Error())
	}
	return a.renderCorpo(e, pedidoId)
}

func (a *App) definirPagador(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	rec, err := a.pb.FindRecordById("pedidos", id)
	if err != nil {
		return erroHtmx(e, "Pedido não encontrado.")
	}
	if rec.GetString("status") == StatusQuitado {
		return erroHtmx(e, "Esse pedido já está pago por todos.")
	}
	rec.Set("pagador", e.Request.FormValue("pagador"))
	if err := a.pb.Save(rec); err != nil {
		return erroHtmx(e, err.Error())
	}
	if a.atualizarQuitacao(id) {
		e.Response.Header().Set("HX-Refresh", "true")
	}
	return a.renderCorpo(e, id)
}

func (a *App) alternarPago(e *core.RequestEvent) error {
	id, pessoa := e.Request.PathValue("id"), e.Request.PathValue("pessoa")
	rec, err := a.pb.FindRecordById("pedidos", id)
	if err != nil {
		return erroHtmx(e, "Pedido não encontrado.")
	}
	if rec.GetString("status") == StatusAberto {
		return erroHtmx(e, "O pagamento é feito depois que o pedido for fechado.")
	}
	// só a própria pessoa ou quem paga a Dilda marcam o pagamento
	if eu := a.atualId(e); eu != pessoa && eu != rec.GetString("pagador") {
		return erroHtmx(e, "Só a própria pessoa ou quem paga a Dilda pode marcar esse pagamento.")
	}
	existente, _ := a.pb.FindFirstRecordByFilter("pagamentos", "pedido = {:pe} && pessoa = {:ps}",
		dbx.Params{"pe": id, "ps": pessoa})
	if existente != nil {
		err = a.pb.Delete(existente)
	} else {
		col, _ := a.pb.FindCollectionByNameOrId("pagamentos")
		r := core.NewRecord(col)
		r.Set("pedido", id)
		r.Set("pessoa", pessoa)
		err = a.pb.Save(r)
	}
	if err != nil {
		return erroHtmx(e, err.Error())
	}
	if a.atualizarQuitacao(id) {
		// mudou entre "aguardando pagamento" e "pago": recarrega para atualizar o cabeçalho
		e.Response.Header().Set("HX-Refresh", "true")
	}
	return a.renderCorpo(e, id)
}

func (a *App) qrPix(e *core.RequestEvent) error {
	pv, err := a.pedidoView(e.Request.PathValue("id"), "", "")
	if err != nil {
		return e.NotFoundError("", nil)
	}
	for _, g := range pv.Grupos {
		if g.Pessoa.Id == e.Request.PathValue("pessoa") && g.PixPayload != "" {
			png, err := qrcode.Encode(g.PixPayload, qrcode.Medium, 320)
			if err != nil {
				return err
			}
			e.Response.Header().Set("Cache-Control", "no-store")
			return e.Blob(http.StatusOK, "image/png", png)
		}
	}
	return e.NotFoundError("", nil)
}

func (a *App) alternarStatus(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	rec, err := a.pb.FindRecordById("pedidos", id)
	if err != nil {
		return e.NotFoundError("", nil)
	}
	if c := rec.GetString("criado_por"); c != "" && c != a.atualId(e) {
		return erro(e, "/pedidos/"+id, "Só quem abriu o pedido pode fechar ou reabrir.")
	}
	switch rec.GetString("status") {
	case StatusAberto:
		rec.Set("status", StatusFechado)
	case StatusFechado:
		rec.Set("status", StatusAberto)
		rec.Set("fecha_em", "") // reaberto à mão: sem horário, senão fecharia de novo na hora
	default:
		return erro(e, "/pedidos/"+id, "Esse pedido já foi pago por todos e não pode ser reaberto.")
	}
	if err := a.pb.Save(rec); err != nil {
		return erro(e, "/pedidos/"+id, err.Error())
	}
	a.atualizarQuitacao(id) // ao fechar, se ninguém deve nada já vira "quitado"
	return e.Redirect(http.StatusSeeOther, "/pedidos/"+id)
}

func (a *App) excluirPedido(e *core.RequestEvent) error {
	rec, err := a.pb.FindRecordById("pedidos", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("", nil)
	}
	if pg := rec.GetString("pagador"); pg != "" && pg != a.atualId(e) {
		return erro(e, "/pedidos/"+rec.Id, "Só quem paga a Dilda pode excluir este pedido.")
	}
	if err := a.pb.Delete(rec); err != nil {
		return erro(e, "/pedidos/"+rec.Id, err.Error())
	}
	return ok(e, "/", "Pedido excluído.")
}

// sino da barra do topo: contador (atualizado a cada 30 s) e lista (ao abrir)
func (a *App) fragNotifContagem(e *core.RequestEvent) error {
	return a.partial(e, "notif-badge", a.pendencias(a.atualId(e)).Qtd())
}

func (a *App) fragNotificacoes(e *core.RequestEvent) error {
	return a.partial(e, "notif-lista", a.pendencias(a.atualId(e)))
}

func (a *App) fragEmFalta(e *core.RequestEvent) error {
	return a.partial(e, "em-falta", a.emFalta())
}
