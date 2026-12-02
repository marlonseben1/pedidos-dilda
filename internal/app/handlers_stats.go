package app

import (
	"bytes"
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"

	"pedidos-dilda/internal/formato"
)

type LinhaRanking struct {
	Nome  string  `db:"nome"`
	Qtd   int     `db:"qtd"`
	Valor float64 `db:"valor"`
}

func (l LinhaRanking) ValorC() int { return formato.Centavos(l.Valor) }

type LinhaSemana struct {
	Semana  string  `db:"semana"`
	Valor   float64 `db:"valor"`
	Pedidos int     `db:"pedidos"`
	Itens   int     `db:"itens"`
}

func (l LinhaSemana) ValorC() int { return formato.Centavos(l.Valor) }
func (l LinhaSemana) Inicio() time.Time {
	t, _ := time.Parse("2006-01-02", l.Semana)
	return t
}
func (l LinhaSemana) Fim() time.Time { return l.Inicio().AddDate(0, 0, 6) }

var periodos = []struct {
	Dias int
	Nome string
}{{28, "4 semanas"}, {91, "3 meses"}, {365, "1 ano"}, {0, "Tudo"}}

// periodo devolve a condição SQL (sobre p.data) e os parâmetros.
func (a *App) periodo(e *core.RequestEvent) (int, string, dbx.Params) {
	dias := 91
	if d, err := strconv.Atoi(e.Request.URL.Query().Get("dias")); err == nil && d >= 0 {
		dias = d
	}
	if dias == 0 {
		return 0, "1=1", dbx.Params{}
	}
	desde := a.hoje().AddDate(0, 0, -dias).Format("2006-01-02")
	return dias, "substr(p.data,1,10) >= {:desde}", dbx.Params{"desde": desde}
}

func (a *App) estatisticas(e *core.RequestEvent) error {
	dias, onde, params := a.periodo(e)
	db := a.pb.DB()

	var semanas []LinhaSemana
	_ = db.NewQuery(`SELECT date(substr(p.data,1,10), '-6 days', 'weekday 1') AS semana,
		SUM(i.qtd*i.preco_unit) AS valor, COUNT(DISTINCT p.id) AS pedidos, SUM(i.qtd) AS itens
		FROM itens i JOIN pedidos p ON p.id = i.pedido WHERE ` + onde + `
		GROUP BY semana ORDER BY semana DESC`).Bind(params).All(&semanas)

	var produtos []LinhaRanking
	_ = db.NewQuery(`SELECT COALESCE(pr.nome, i.descricao) AS nome, SUM(i.qtd) AS qtd, SUM(i.qtd*i.preco_unit) AS valor
		FROM itens i JOIN pedidos p ON p.id = i.pedido LEFT JOIN produtos pr ON pr.id = i.produto
		WHERE ` + onde + ` GROUP BY i.produto ORDER BY qtd DESC, valor DESC`).Bind(params).All(&produtos)

	var sabores []LinhaRanking
	_ = db.NewQuery(`SELECT COALESCE(pr.nome || ' · ' || v.nome, i.descricao) AS nome, SUM(i.qtd) AS qtd, SUM(i.qtd*i.preco_unit) AS valor
		FROM itens i JOIN pedidos p ON p.id = i.pedido
		LEFT JOIN produtos pr ON pr.id = i.produto LEFT JOIN variacoes v ON v.id = i.variacao
		WHERE ` + onde + ` AND i.variacao != '' GROUP BY i.variacao ORDER BY qtd DESC, valor DESC LIMIT 20`).Bind(params).All(&sabores)

	var pessoas []LinhaRanking
	_ = db.NewQuery(`SELECT COALESCE(pe.nome,'?') AS nome, SUM(i.qtd) AS qtd, SUM(i.qtd*i.preco_unit) AS valor
		FROM itens i JOIN pedidos p ON p.id = i.pedido LEFT JOIN pessoas pe ON pe.id = i.pessoa
		WHERE ` + onde + ` GROUP BY i.pessoa ORDER BY valor DESC`).Bind(params).All(&pessoas)

	totalC, nPedidos, maxSemana := 0, 0, 0
	for _, s := range semanas {
		totalC += s.ValorC()
		nPedidos += s.Pedidos
		if s.ValorC() > maxSemana {
			maxSemana = s.ValorC()
		}
	}
	mediaSemanaC := 0
	if len(semanas) > 0 {
		mediaSemanaC = totalC / len(semanas)
	}
	maxProd, maxSabor := 0, 0
	if len(produtos) > 0 {
		maxProd = produtos[0].Qtd
	}
	if len(sabores) > 0 {
		maxSabor = sabores[0].Qtd
	}

	return a.render(e, "estatisticas.html", "Estatísticas", "estatisticas", map[string]any{
		"Dias": dias, "Periodos": periodos,
		"Semanas": semanas, "MaxSemana": maxSemana,
		"Produtos": produtos, "MaxProd": maxProd,
		"Sabores": sabores, "MaxSabor": maxSabor,
		"Pessoas": pessoas,
		"TotalC":  totalC, "NPedidos": nPedidos, "MediaSemanaC": mediaSemanaC,
	})
}

// ---------- CSV (abre direto no Excel/Sheets em português) ----------

type linhaCSV struct {
	Data      string  `db:"data"`
	Pedido    string  `db:"pedido"`
	PedidoId  string  `db:"pedido_id"`
	Pessoa    string  `db:"pessoa"`
	Produto   string  `db:"produto"`
	Descricao string  `db:"descricao"`
	Qtd       int     `db:"qtd"`
	Preco     float64 `db:"preco"`
	Pagador   string  `db:"pagador"`
	Pago      int     `db:"pago"`
}

func (a *App) escreverCSV(e *core.RequestEvent, nomeArquivo, onde string, params dbx.Params) error {
	var linhas []linhaCSV
	err := a.pb.DB().NewQuery(`SELECT substr(p.data,1,10) AS data, p.nome AS pedido, p.id AS pedido_id,
		COALESCE(pe.nome,'') AS pessoa, COALESCE(pr.nome,'') AS produto, i.descricao,
		i.qtd, i.preco_unit AS preco, COALESCE(pa.nome,'') AS pagador,
		(SELECT COUNT(*) FROM pagamentos pg WHERE pg.pedido = p.id AND pg.pessoa = i.pessoa) AS pago
		FROM itens i JOIN pedidos p ON p.id = i.pedido
		LEFT JOIN pessoas pe ON pe.id = i.pessoa
		LEFT JOIN produtos pr ON pr.id = i.produto
		LEFT JOIN pessoas pa ON pa.id = p.pagador
		WHERE ` + onde + ` ORDER BY p.data, p.created, pe.nome, i.created`).Bind(params).All(&linhas)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // BOM: Excel reconhece UTF-8
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{"data", "pedido", "pedido_id", "pessoa", "produto", "item", "qtd", "preco_unit", "total", "pagador", "pago"})
	for _, l := range linhas {
		pc := formato.Centavos(l.Preco)
		pago := "não"
		if l.Pago > 0 || l.Pessoa == l.Pagador {
			pago = "sim"
		}
		_ = w.Write([]string{l.Data, l.Pedido, l.PedidoId, l.Pessoa, l.Produto, l.Descricao, strconv.Itoa(l.Qtd),
			formato.Decimal(pc), formato.Decimal(pc * l.Qtd), l.Pagador, pago})
	}
	w.Flush()

	e.Response.Header().Set("Content-Disposition", `attachment; filename="`+nomeArquivo+`"`)
	return e.Blob(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

func (a *App) csvPedido(e *core.RequestEvent) error {
	rec, err := a.pb.FindRecordById("pedidos", e.Request.PathValue("id"))
	if err != nil {
		return e.NotFoundError("", nil)
	}
	slug := strings.ToLower(strings.ReplaceAll(formato.SemAcento(rec.GetString("nome")), " ", "-"))
	nome := rec.GetDateTime("data").Time().Format("2006-01-02") + "-" + slug + ".csv"
	return a.escreverCSV(e, nome, "p.id = {:id}", dbx.Params{"id": rec.Id})
}

func (a *App) exportarCSV(e *core.RequestEvent) error {
	_, onde, params := a.periodo(e)
	return a.escreverCSV(e, "pedidos-dilda-"+a.hoje().Format("2006-01-02")+".csv", onde, params)
}
