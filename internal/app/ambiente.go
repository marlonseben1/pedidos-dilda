package app

import (
	"net"

	"github.com/pocketbase/pocketbase/core"
)

// Ambientes: cada um é uma instância separada do app, com o próprio banco.
//
//	producao → pedidos de verdade (porta 8090, pb_data/)
//	staging  → testes (porta 8091, pb_data_staging/)
const (
	AmbienteProducao = "producao"
	AmbienteStaging  = "staging"
)

func (a *App) staging() bool { return a.ambiente == AmbienteStaging }

// cookiePessoa: um por ambiente. Sem isso, se cadastrar no staging
// "deslogaria" a pessoa na produção (cookie não distingue porta).
func (a *App) cookiePessoa() string {
	if a.staging() {
		return "dilda_pessoa_staging"
	}
	return "dilda_pessoa"
}

// Ambiente é o que o menu de configurações precisa.
type Ambiente struct {
	Atual     string // producao | staging
	OutroURL  string // link para a outra instância ("" = não configurado)
	EhStaging bool
}

// ambienteView monta o link para o outro ambiente: mesmo host, outra porta.
func (a *App) ambienteView(e *core.RequestEvent) Ambiente {
	amb := Ambiente{Atual: a.ambiente, EhStaging: a.staging()}
	if a.outraPorta == "" {
		return amb
	}
	host := e.Request.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	esquema := "http"
	if e.Request.TLS != nil || e.Request.Header.Get("X-Forwarded-Proto") == "https" {
		esquema = "https"
	}
	amb.OutroURL = esquema + "://" + net.JoinHostPort(host, a.outraPorta) + "/"
	return amb
}
