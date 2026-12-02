package app

import (
	"log"
	"time"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/tools/types"
)

// fecharVencidos fecha os pedidos abertos cujo horário de fechamento já passou.
// Roda a cada minuto (cron) e também antes de qualquer alteração no pedido,
// para ninguém conseguir adicionar item depois da hora.
func (a *App) fecharVencidos() {
	agora := types.NowDateTime().String()
	recs, err := a.pb.FindRecordsByFilter("pedidos",
		"status = 'aberto' && fecha_em != '' && fecha_em <= {:agora}", "", 0, 0, dbx.Params{"agora": agora})
	if err != nil {
		return
	}
	for _, r := range recs {
		r.Set("status", StatusFechado)
		if err := a.pb.Save(r); err != nil {
			log.Println("fechar pedido", r.Id, err)
			continue
		}
		a.atualizarQuitacao(r.Id)
	}
}

// horarioFechamento junta o dia do pedido com "HH:MM" no fuso local.
func (a *App) horarioFechamento(dia time.Time, hhmm string) (time.Time, bool) {
	h, err := time.Parse("15:04", hhmm)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(dia.Year(), dia.Month(), dia.Day(), h.Hour(), h.Minute(), 0, 0, a.fuso), true
}

// horaPadrao: agora + 30 min, arredondado para os próximos 5 min.
func (a *App) horaPadrao() string {
	t := time.Now().In(a.fuso).Add(30 * time.Minute)
	t = t.Add(time.Duration((5-t.Minute()%5)%5) * time.Minute)
	return t.Format("15:04")
}

// Timer é o que os templates precisam para mostrar a contagem regressiva.
type Timer struct {
	ISO  string // UTC, para o JS
	Hora string // "11:30" no fuso local
}

func (a *App) timer(t time.Time) *Timer {
	if t.IsZero() {
		return nil
	}
	return &Timer{ISO: t.UTC().Format(time.RFC3339), Hora: t.In(a.fuso).Format("15:04")}
}
