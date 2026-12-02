package app

import (
	"sort"
	"time"

	"github.com/pocketbase/dbx"

	"pedidos-dilda/internal/formato"
)

// Estados do pedido:
//
//	aberto  → aceita itens
//	fechado → sem itens novos, aguardando pagamentos (há pendências)
//	quitado → todo mundo pagou quem pagou a Dilda
const (
	StatusAberto  = "aberto"
	StatusFechado = "fechado"
	StatusQuitado = "quitado"
)

// atualizarQuitacao alterna entre "fechado" e "quitado" conforme os pagamentos.
// Pedido aberto não é tocado. Devolve true se o status mudou.
func (a *App) atualizarQuitacao(pedidoId string) bool {
	rec, err := a.pb.FindRecordById("pedidos", pedidoId)
	if err != nil || rec.GetString("status") == StatusAberto {
		return false
	}
	novo := StatusFechado
	if pagador := rec.GetString("pagador"); pagador != "" {
		var devendo int
		_ = a.pb.DB().NewQuery(`SELECT COUNT(DISTINCT i.pessoa) FROM itens i
			WHERE i.pedido = {:p} AND i.pessoa != {:pg}
			AND NOT EXISTS (SELECT 1 FROM pagamentos x WHERE x.pedido = i.pedido AND x.pessoa = i.pessoa)`).
			Bind(dbx.Params{"p": pedidoId, "pg": pagador}).Row(&devendo)
		if devendo == 0 {
			novo = StatusQuitado
		}
	}
	if rec.GetString("status") == novo {
		return false
	}
	rec.Set("status", novo)
	return a.pb.Save(rec) == nil
}

// Pendencia: alguém que ainda não pagou quem pagou a Dilda num pedido fechado.
type Pendencia struct {
	PedidoId  string  `db:"pedido_id"`
	Codigo    string  `db:"codigo"`
	Data      string  `db:"data"`
	PagadorId string  `db:"pagador_id"`
	Pagador   string  `db:"pagador"`
	DevedorId string  `db:"devedor_id"`
	Devedor   string  `db:"devedor"`
	Valor     float64 `db:"valor"`
}

func (p Pendencia) ValorC() int { return formato.Centavos(p.Valor) }
func (p Pendencia) Dia() time.Time {
	t, _ := time.Parse("2006-01-02", formato.Prefixo(p.Data, 10))
	return t
}

type Pendencias struct {
	Devo      []Pendencia // eu devo para alguém
	AReceber  []Pendencia // alguém me deve
	DevoC     int
	AReceberC int
}

func (p Pendencias) Qtd() int { return len(p.Devo) + len(p.AReceber) }

func (p Pendencias) Vazio() bool { return len(p.Devo) == 0 && len(p.AReceber) == 0 }

func (a *App) pendencias(pessoaId string) Pendencias {
	var rows []Pendencia
	_ = a.pb.DB().NewQuery(`SELECT p.id AS pedido_id, p.nome AS codigo, p.data,
			p.pagador AS pagador_id, pa.nome AS pagador, i.pessoa AS devedor_id, pe.nome AS devedor,
			SUM(i.qtd * i.preco_unit) AS valor
		FROM itens i
		JOIN pedidos p ON p.id = i.pedido
		JOIN pessoas pa ON pa.id = p.pagador
		JOIN pessoas pe ON pe.id = i.pessoa
		WHERE p.status = 'fechado' AND i.pessoa != p.pagador
		  AND (i.pessoa = {:eu} OR p.pagador = {:eu})
		  AND NOT EXISTS (SELECT 1 FROM pagamentos x WHERE x.pedido = p.id AND x.pessoa = i.pessoa)
		GROUP BY p.id, i.pessoa
		ORDER BY p.data, p.created`).Bind(dbx.Params{"eu": pessoaId}).All(&rows)

	var out Pendencias
	for _, r := range rows {
		if r.DevedorId == pessoaId {
			out.Devo = append(out.Devo, r)
			out.DevoC += r.ValorC()
		} else {
			out.AReceber = append(out.AReceber, r)
			out.AReceberC += r.ValorC()
		}
	}
	sort.SliceStable(out.AReceber, func(i, j int) bool { return out.AReceber[i].Devedor < out.AReceber[j].Devedor })
	return out
}
