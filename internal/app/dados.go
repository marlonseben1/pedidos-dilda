package app

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"

	"pedidos-dilda/internal/formato"
	"pedidos-dilda/internal/pix"
)

type Pessoa struct {
	Id, Nome, PixTipo, PixChave string
}

type Variacao struct {
	Id, Nome     string
	PrecoC       int  // preço efetivo em centavos
	PrecoProprio bool // true se não herda do produto
	Ativo        bool
	EmFalta      bool
}

type Produto struct {
	Id, Nome, Categoria string
	PrecoC              int
	Ativo, EmFalta      bool
	Variacoes           []Variacao
}

func (p Produto) VariacoesAtivas() []Variacao {
	var out []Variacao
	for _, v := range p.Variacoes {
		if v.Ativo {
			out = append(out, v)
		}
	}
	return out
}

// Disponivel: dá pra pedir pelo menos uma opção desse produto.
func (p Produto) Disponivel() bool {
	if !p.Ativo || p.EmFalta {
		return false
	}
	ativas := p.VariacoesAtivas()
	if len(ativas) == 0 {
		return true
	}
	for _, v := range ativas {
		if !v.EmFalta {
			return true
		}
	}
	return false
}

type Categoria struct {
	Nome     string
	Produtos []Produto
}

var ordemCategorias = map[string]int{"Bebidas": 1, "Salgados": 2, "Doces": 3}

func (h *App) pessoas() []Pessoa {
	recs, _ := h.pb.FindAllRecords("pessoas")
	out := make([]Pessoa, 0, len(recs))
	for _, r := range recs {
		out = append(out, pessoaDe(r))
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Nome) < strings.ToLower(out[j].Nome) })
	return out
}

// ChavePix é a chave no formato que o banco aceita (usada no QR e no "copiar").
func (p Pessoa) ChavePix() string { return pix.Chave(p.PixTipo, p.PixChave) }

func pessoaDe(r *core.Record) Pessoa {
	return Pessoa{Id: r.Id, Nome: r.GetString("nome"), PixTipo: r.GetString("pix_tipo"), PixChave: r.GetString("pix_chave")}
}

func (h *App) catalogo(incluirInativos bool) []Produto {
	prodRecs, _ := h.pb.FindAllRecords("produtos")
	varRecs, _ := h.pb.FindAllRecords("variacoes")

	porProduto := map[string][]*core.Record{}
	for _, v := range varRecs {
		porProduto[v.GetString("produto")] = append(porProduto[v.GetString("produto")], v)
	}

	var out []Produto
	for _, r := range prodRecs {
		if !incluirInativos && !r.GetBool("ativo") {
			continue
		}
		p := produtoDe(r, porProduto[r.Id])
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Nome) < strings.ToLower(out[j].Nome) })
	return out
}

func produtoDe(r *core.Record, vars []*core.Record) Produto {
	p := Produto{
		Id: r.Id, Nome: r.GetString("nome"), Categoria: r.GetString("categoria"),
		PrecoC: formato.Centavos(r.GetFloat("preco")), Ativo: r.GetBool("ativo"), EmFalta: r.GetBool("em_falta"),
	}
	sort.Slice(vars, func(i, j int) bool { return vars[i].GetString("created") < vars[j].GetString("created") })
	for _, v := range vars {
		pc := formato.Centavos(v.GetFloat("preco"))
		vv := Variacao{Id: v.Id, Nome: v.GetString("nome"), PrecoC: p.PrecoC, Ativo: v.GetBool("ativo"), EmFalta: v.GetBool("em_falta")}
		if pc > 0 {
			vv.PrecoC, vv.PrecoProprio = pc, true
		}
		p.Variacoes = append(p.Variacoes, vv)
	}
	return p
}

func (h *App) produto(id string) (Produto, error) {
	r, err := h.pb.FindRecordById("produtos", id)
	if err != nil {
		return Produto{}, err
	}
	vars, _ := h.pb.FindAllRecords("variacoes", dbx.HashExp{"produto": id})
	return produtoDe(r, vars), nil
}

func agruparCategorias(prods []Produto) []Categoria {
	idx := map[string]int{}
	var cats []Categoria
	for _, p := range prods {
		nome := p.Categoria
		if nome == "" {
			nome = "Outros"
		}
		i, ok := idx[nome]
		if !ok {
			i = len(cats)
			idx[nome] = i
			cats = append(cats, Categoria{Nome: nome})
		}
		cats[i].Produtos = append(cats[i].Produtos, p)
	}
	sort.SliceStable(cats, func(i, j int) bool {
		oi, oj := ordemCategorias[cats[i].Nome], ordemCategorias[cats[j].Nome]
		if oi == 0 {
			oi = 99
		}
		if oj == 0 {
			oj = 99
		}
		if oi != oj {
			return oi < oj
		}
		return cats[i].Nome < cats[j].Nome
	})
	return cats
}

func (h *App) categoriasExistentes() []string {
	var nomes []string
	_ = h.pb.DB().NewQuery("SELECT DISTINCT categoria FROM produtos WHERE categoria != '' ORDER BY categoria").Column(&nomes)
	return nomes
}

// ---------- pedidos ----------

type ItemView struct {
	Id, Desc           string
	Qtd                int
	PrecoUnitC, TotalC int
}

type Grupo struct {
	Pessoa     Pessoa
	Itens      []ItemView
	TotalC     int
	Pago       bool
	EhPagador  bool
	PixPayload string
}

type LinhaResumo struct {
	Qtd  int
	Desc string
}

type PedidoView struct {
	Id, Nome         string
	Status, Obs      string
	Data             time.Time
	Pagador          *Pessoa
	CriadoPor        string
	AlguemPagou      bool
	Timer            *Timer // horário em que fecha sozinho (nil = sem horário)
	Grupos           []Grupo
	TotalC, QtdItens int
	Resumo           []LinhaResumo
	ResumoTexto      string
	TodasPessoas     []Pessoa
	AtualId          string
	ParaId           string // quem está "no carrinho": aparece primeiro
	FaltaPagarC      int
	PessoasPendentes int
}

func (p PedidoView) Aberto() bool  { return p.Status == StatusAberto }
func (p PedidoView) Quitado() bool { return p.Status == StatusQuitado }

// MostrarResumo: o resumo para a loja só é útil até o pedido ser feito na Dilda,
// ou seja, enquanto aberto e logo após fechar. Some quando alguém já pagou ou quando quitou.
func (p PedidoView) MostrarResumo() bool {
	if !p.VeTudo() || len(p.Resumo) == 0 {
		return false
	}
	return p.Aberto() || (p.Status == StatusFechado && !p.AlguemPagou)
}

// StatusTexto é o que aparece no selo do pedido.
func (p PedidoView) StatusTexto() string { return statusTexto(p.Status) }

func statusTexto(s string) string {
	switch s {
	case StatusFechado:
		return "aguardando pagamento"
	case StatusQuitado:
		return "pago"
	}
	return s
}

// VeTudo: quem paga a Dilda vê o pedido de todo mundo (é quem faz o pedido na loja).
func (p PedidoView) VeTudo() bool { return p.Pagador != nil && p.Pagador.Id == p.AtualId }

// PodeFechar: só quem abriu o pedido fecha/reabre (pedidos antigos, sem autor: qualquer um).
func (p PedidoView) PodeFechar() bool { return p.CriadoPor == "" || p.CriadoPor == p.AtualId }

// PodeExcluir: só quem paga a Dilda exclui (ou qualquer um, se ninguém foi definido ainda).
func (p PedidoView) PodeExcluir() bool { return p.Pagador == nil || p.Pagador.Id == p.AtualId }

func (p PedidoView) ParaTemItens() bool {
	for _, g := range p.Grupos {
		if g.Pessoa.Id == p.ParaId {
			return true
		}
	}
	return false
}

func (h *App) pedidoView(id, atualId, paraId string) (*PedidoView, error) {
	rec, err := h.pb.FindRecordById("pedidos", id)
	if err != nil {
		return nil, err
	}
	pessoas := h.pessoas()
	porId := map[string]Pessoa{}
	for _, p := range pessoas {
		porId[p.Id] = p
	}

	pv := &PedidoView{
		Id: rec.Id, Nome: rec.GetString("nome"), Status: rec.GetString("status"), Obs: rec.GetString("obs"),
		Data: rec.GetDateTime("data").Time(), TodasPessoas: pessoas, AtualId: atualId, ParaId: paraId,
	}
	pv.CriadoPor = rec.GetString("criado_por")
	pv.Timer = h.timer(rec.GetDateTime("fecha_em").Time())
	if pg, ok := porId[rec.GetString("pagador")]; ok {
		pv.Pagador = &pg
	}

	itens, _ := h.pb.FindRecordsByFilter("itens", "pedido = {:p}", "created", 0, 0, dbx.Params{"p": id})
	pagos := map[string]bool{}
	pags, _ := h.pb.FindAllRecords("pagamentos", dbx.HashExp{"pedido": id})
	for _, pg := range pags {
		pagos[pg.GetString("pessoa")] = true
	}
	pv.AlguemPagou = len(pags) > 0

	grupoIdx := map[string]int{}
	resumoIdx := map[string]int{}
	for _, it := range itens {
		pid := it.GetString("pessoa")
		gi, ok := grupoIdx[pid]
		if !ok {
			gi = len(pv.Grupos)
			grupoIdx[pid] = gi
			pv.Grupos = append(pv.Grupos, Grupo{Pessoa: porId[pid], Pago: pagos[pid]})
		}
		iv := ItemView{Id: it.Id, Desc: it.GetString("descricao"), Qtd: it.GetInt("qtd"), PrecoUnitC: formato.Centavos(it.GetFloat("preco_unit"))}
		iv.TotalC = iv.Qtd * iv.PrecoUnitC
		pv.Grupos[gi].Itens = append(pv.Grupos[gi].Itens, iv)
		pv.Grupos[gi].TotalC += iv.TotalC
		pv.TotalC += iv.TotalC
		pv.QtdItens += iv.Qtd

		chave := it.GetString("produto") + "|" + it.GetString("variacao")
		ri, ok := resumoIdx[chave]
		if !ok {
			ri = len(pv.Resumo)
			resumoIdx[chave] = ri
			pv.Resumo = append(pv.Resumo, LinhaResumo{Desc: strings.ReplaceAll(iv.Desc, " · ", " ")})
		}
		pv.Resumo[ri].Qtd += iv.Qtd
	}

	// o carrinho de quem está pedindo primeiro, depois ordem alfabética
	sort.SliceStable(pv.Grupos, func(i, j int) bool {
		if (pv.Grupos[i].Pessoa.Id == paraId) != (pv.Grupos[j].Pessoa.Id == paraId) {
			return pv.Grupos[i].Pessoa.Id == paraId
		}
		return strings.ToLower(pv.Grupos[i].Pessoa.Nome) < strings.ToLower(pv.Grupos[j].Pessoa.Nome)
	})

	for i := range pv.Grupos {
		g := &pv.Grupos[i]
		if pv.Pagador == nil {
			continue
		}
		if g.Pessoa.Id == pv.Pagador.Id {
			g.EhPagador = true
			continue
		}
		if !g.Pago {
			pv.FaltaPagarC += g.TotalC
			pv.PessoasPendentes++
		}
		if pv.Pagador.PixChave != "" && g.TotalC > 0 {
			g.PixPayload = pix.Payload(pv.Pagador.ChavePix(), pv.Pagador.Nome, h.cidadePix, g.TotalC)
		}
	}

	var linhas []string
	for _, r := range pv.Resumo {
		linhas = append(linhas, strconv.Itoa(r.Qtd)+" "+r.Desc)
	}
	pv.ResumoTexto = strings.Join(linhas, "\n")
	return pv, nil
}

type PedidoLinha struct {
	Id        string  `db:"id"`
	Nome      string  `db:"nome"`
	Data      string  `db:"data"`
	Status    string  `db:"status"`
	Obs       string  `db:"obs"`
	Pagador   string  `db:"pagador"`
	Total     float64 `db:"total"`
	Pessoas   int     `db:"pessoas"`
	Itens     int     `db:"itens"`
	FechaEm   string  `db:"fecha_em"`
	Pendentes int     `db:"pendentes"` // quantas pessoas ainda não pagaram
	Timer     *Timer  `db:"-"`
}

func (l PedidoLinha) StatusTexto() string { return statusTexto(l.Status) }

func (l PedidoLinha) TotalC() int { return formato.Centavos(l.Total) }
func (l PedidoLinha) Dia() time.Time {
	t, _ := time.Parse("2006-01-02", formato.Prefixo(l.Data, 10))
	return t
}

func (h *App) listarPedidos(where string, limite int) []PedidoLinha {
	var rows []PedidoLinha
	q := `SELECT p.id, p.nome, p.data, p.fecha_em, p.status, p.obs, COALESCE(pa.nome,'') AS pagador,
		COALESCE(SUM(i.qtd * i.preco_unit),0) AS total,
		COUNT(DISTINCT i.pessoa) AS pessoas, COALESCE(SUM(i.qtd),0) AS itens,
		(SELECT COUNT(DISTINCT i2.pessoa) FROM itens i2 WHERE i2.pedido = p.id AND i2.pessoa != p.pagador
			AND NOT EXISTS (SELECT 1 FROM pagamentos x WHERE x.pedido = p.id AND x.pessoa = i2.pessoa)) AS pendentes
		FROM pedidos p
		LEFT JOIN pessoas pa ON pa.id = p.pagador
		LEFT JOIN itens i ON i.pedido = p.id
		WHERE ` + where + `
		GROUP BY p.id ORDER BY p.data DESC, p.created DESC LIMIT {:lim}`
	_ = h.pb.DB().NewQuery(q).Bind(dbx.Params{"lim": limite}).All(&rows)
	for i := range rows {
		if dt, err := types.ParseDateTime(rows[i].FechaEm); err == nil {
			rows[i].Timer = h.timer(dt.Time())
		}
	}
	return rows
}

// ---------- em falta ----------

type EmFalta struct {
	Produto  string
	Variacao string
}

func (h *App) emFalta() []EmFalta {
	var out []EmFalta
	for _, p := range h.catalogo(false) {
		if p.EmFalta {
			out = append(out, EmFalta{Produto: p.Nome})
			continue
		}
		for _, v := range p.VariacoesAtivas() {
			if v.EmFalta {
				out = append(out, EmFalta{Produto: p.Nome, Variacao: v.Nome})
			}
		}
	}
	return out
}
