package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"

	_ "pedidos-dilda/migrations"
)

//go:embed templates static
var assets embed.FS

type app struct {
	pb        *pocketbase.PocketBase
	paginas   map[string]*template.Template
	codigo    string // código de acesso compartilhado (vazio = sem trava)
	cidadePix string
	fuso      *time.Location
}

func env(k, padrao string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return padrao
}

func main() {
	fuso, err := time.LoadLocation(env("APP_FUSO", "America/Sao_Paulo"))
	if err != nil {
		log.Fatal(err)
	}
	a := &app{
		pb:        pocketbase.New(),
		codigo:    os.Getenv("ACESSO_CODIGO"),
		cidadePix: env("PIX_CIDADE", "BRASIL"),
		fuso:      fuso,
	}
	a.paginas = carregarTemplates()
	if a.codigo == "" {
		log.Println("AVISO: ACESSO_CODIGO não definido, o app está aberto para quem tiver a URL")
	}

	a.pb.OnServe().BindFunc(func(se *core.ServeEvent) error {
		a.pb.Cron().MustAdd("fechar_pedidos", "* * * * *", a.fecharVencidos)
		static, _ := fs.Sub(assets, "static")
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
		return se.Next()
	})

	if err := a.pb.Start(); err != nil {
		log.Fatal(err)
	}
}

// ---------- acesso por código compartilhado ----------

const cookieAcesso = "dilda_acesso"
const cookiePessoa = "dilda_pessoa"
const umAno = 365 * 24 * 3600

func (a *app) tokenAcesso() string {
	s := sha256.Sum256([]byte("pedidos-dilda:" + a.codigo))
	return hex.EncodeToString(s[:])
}

func (a *app) exigeAcesso(e *core.RequestEvent) error {
	if a.codigo == "" {
		return e.Next()
	}
	if c, err := e.Request.Cookie(cookieAcesso); err == nil &&
		subtle.ConstantTimeCompare([]byte(c.Value), []byte(a.tokenAcesso())) == 1 {
		return e.Next()
	}
	destino := "/entrar?volta=" + url.QueryEscape(e.Request.URL.RequestURI())
	if e.Request.Header.Get("HX-Request") != "" {
		e.Response.Header().Set("HX-Redirect", destino)
		return e.NoContent(http.StatusUnauthorized)
	}
	return e.Redirect(http.StatusSeeOther, destino)
}

func (a *app) entrarForm(e *core.RequestEvent) error {
	return a.render(e, "entrar.html", "Entrar", "", map[string]any{"Volta": e.Request.URL.Query().Get("volta"), "Erro": false})
}

func (a *app) entrar(e *core.RequestEvent) error {
	volta := voltaSegura(e.Request.FormValue("volta"))
	if a.codigo != "" && subtle.ConstantTimeCompare([]byte(e.Request.FormValue("codigo")), []byte(a.codigo)) != 1 {
		time.Sleep(500 * time.Millisecond)
		return a.render(e, "entrar.html", "Entrar", "", map[string]any{"Volta": volta, "Erro": true})
	}
	e.SetCookie(&http.Cookie{Name: cookieAcesso, Value: a.tokenAcesso(), Path: "/", MaxAge: umAno, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return e.Redirect(http.StatusSeeOther, volta)
}

// exigePessoa manda para o onboarding quem ainda não se identificou neste navegador.
func (a *app) exigePessoa(e *core.RequestEvent) error {
	if id := a.atualId(e); id != "" {
		if _, err := a.pb.FindRecordById("pessoas", id); err == nil {
			return e.Next()
		}
	}
	destino := "/bem-vindo"
	if v := e.Request.URL.RequestURI(); e.Request.Method == http.MethodGet && v != "/" {
		destino += "?volta=" + url.QueryEscape(v)
	}
	if e.Request.Header.Get("HX-Request") != "" {
		e.Response.Header().Set("HX-Redirect", destino)
		return e.NoContent(http.StatusUnauthorized)
	}
	return e.Redirect(http.StatusSeeOther, destino)
}
