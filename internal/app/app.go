// Package app é o sistema de pedidos: rotas, handlers e telas, sobre o PocketBase.
package app

import (
	"html/template"
	"io/fs"
	"log"
	"time"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	"pedidos-dilda/web"
)

// Config vem das variáveis de ambiente (veja main.go).
type Config struct {
	CodigoAcesso string         // código compartilhado; vazio = sem trava
	CidadePix    string         // cidade que vai no Pix copia e cola
	Fuso         *time.Location // fuso para "hoje" e horário de fechamento
	Ambiente     string         // "producao" (padrão) ou "staging"
	OutraPorta   string         // porta da outra instância, para o menu de ambiente
}

type App struct {
	pb         *pocketbase.PocketBase
	paginas    map[string]*template.Template
	codigo     string
	cidadePix  string
	fuso       *time.Location
	ambiente   string
	outraPorta string
}

func New(cfg Config) *App {
	a := &App{
		pb:         pocketbase.New(),
		paginas:    carregarTemplates(),
		codigo:     cfg.CodigoAcesso,
		cidadePix:  cfg.CidadePix,
		fuso:       cfg.Fuso,
		ambiente:   cfg.Ambiente,
		outraPorta: cfg.OutraPorta,
	}
	if a.ambiente != AmbienteStaging {
		a.ambiente = AmbienteProducao
	}
	log.Println("ambiente:", a.ambiente)
	if a.codigo == "" {
		log.Println("AVISO: ACESSO_CODIGO não definido, o app está aberto para quem tiver a URL")
	}
	a.pb.OnServe().BindFunc(func(se *core.ServeEvent) error {
		a.rotas(se)
		return se.Next()
	})
	return a
}

// Start roda o CLI do PocketBase (serve, superuser, migrate...).
func (a *App) Start() error { return a.pb.Start() }

func (a *App) rotas(se *core.ServeEvent) {
	a.pb.Cron().MustAdd("fechar_pedidos", "* * * * *", a.fecharVencidos)
	static, _ := fs.Sub(web.Assets, "static")
	se.Router.GET("/static/{path...}", apis.Static(static, false))
	se.Router.GET("/entrar", a.entrarForm)
	se.Router.POST("/entrar", a.entrar)

	g := se.Router.Group("")
	g.BindFunc(a.exigeAcesso)
	g.GET("/bem-vindo", a.bemVindoForm)
	g.POST("/bem-vindo", a.bemVindo)

	// daqui pra baixo precisa saber quem é a pessoa (onboarding)
	g = g.Group("")
	g.BindFunc(a.exigePessoa)

	g.GET("/{$}", a.home)
	g.POST("/eu", a.definirEu)

	g.POST("/pedidos", a.criarPedido)
	g.GET("/pedidos/{id}", a.verPedido)
	g.GET("/pedidos/{id}/csv", a.csvPedido)
	g.POST("/pedidos/{id}/carrinho", a.carrinho)
	g.GET("/pedidos/{id}/corpo", a.corpo)
	g.POST("/pedidos/{id}/pagador", a.definirPagador)
	g.POST("/pedidos/{id}/pago/{pessoa}", a.alternarPago)
	g.GET("/pedidos/{id}/pix/{pessoa}", a.qrPix)
	g.POST("/pedidos/{id}/status", a.alternarStatus)
	g.POST("/pedidos/{id}/excluir", a.excluirPedido)
	g.POST("/itens/{id}/qtd", a.alterarQtd)

	g.GET("/fragmentos/em-falta", a.fragEmFalta)
	g.GET("/fragmentos/notificacoes", a.fragNotificacoes)
	g.GET("/fragmentos/notificacoes/contagem", a.fragNotifContagem)

	g.GET("/produtos", a.listarProdutos)
	g.POST("/produtos", a.criarProduto)
	g.GET("/produtos/{id}", a.editarProdutoForm)
	g.POST("/produtos/{id}", a.salvarProduto)
	g.POST("/produtos/{id}/falta", a.alternarFaltaProduto)
	g.POST("/produtos/{id}/excluir", a.excluirProduto)
	g.POST("/produtos/{id}/variacoes", a.criarVariacao)
	g.POST("/variacoes/{id}", a.salvarVariacao)
	g.POST("/variacoes/{id}/falta", a.alternarFaltaVariacao)
	g.POST("/variacoes/{id}/excluir", a.excluirVariacao)

	g.GET("/pessoas", a.listarPessoas)
	g.POST("/pessoas", a.criarPessoa)
	g.POST("/pessoas/{id}", a.salvarPessoa)

	g.GET("/estatisticas", a.estatisticas)
	g.GET("/export.csv", a.exportarCSV)
}
