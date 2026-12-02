package app

import (
	"bytes"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"path"

	"github.com/pocketbase/pocketbase/core"

	"pedidos-dilda/internal/formato"
	"pedidos-dilda/web"
)

var funcoes = template.FuncMap{
	"brl":       formato.BRL,
	"decimal":   formato.Decimal,
	"dataBR":    formato.DataBR,
	"diaSemana": formato.DiaSemana,
	"pct": func(v, max int) int {
		if max <= 0 {
			return 0
		}
		return v * 100 / max
	},
	"add": func(a, b int) int { return a + b },
	"dict": func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i+1 < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	},
}

func carregarTemplates() map[string]*template.Template {
	out := map[string]*template.Template{}
	paginas, _ := fs.Glob(web.Assets, "templates/*.html")
	for _, p := range paginas {
		nome := path.Base(p)
		if nome == "layout.html" {
			continue
		}
		out[nome] = template.Must(template.New(nome).Funcs(funcoes).ParseFS(web.Assets,
			"templates/layout.html", "templates/partials/*.html", p))
	}
	out["_partials"] = template.Must(template.New("_partials").Funcs(funcoes).ParseFS(web.Assets, "templates/partials/*.html"))
	return out
}

type Pagina struct {
	Titulo  string
	Nav     string
	Atual   *Pessoa
	Pessoas []Pessoa
	Msg     string
	Erro    string
	Dados   any
	Notif   int // pendências do usuário atual (contador do sino)
	Amb     Ambiente
}

func (a *App) atual(e *core.RequestEvent, pessoas []Pessoa) *Pessoa {
	id := a.atualId(e)
	for _, p := range pessoas {
		if p.Id == id {
			return &p
		}
	}
	return nil
}

// atualId: quem está usando este navegador. No staging, se ainda não houver
// cookie próprio, reaproveita o da produção (as pessoas foram copiadas de lá).
func (a *App) atualId(e *core.RequestEvent) string {
	if c, err := e.Request.Cookie(a.cookiePessoa()); err == nil && c.Value != "" {
		return c.Value
	}
	if a.staging() {
		if c, err := e.Request.Cookie("dilda_pessoa"); err == nil && c.Value != "" {
			if _, err := a.pb.FindRecordById("pessoas", c.Value); err == nil {
				return c.Value
			}
		}
	}
	return ""
}

func (a *App) render(e *core.RequestEvent, pagina, titulo, nav string, dados any) error {
	pessoas := a.pessoas()
	q := e.Request.URL.Query()
	pg := Pagina{
		Titulo: titulo, Nav: nav, Pessoas: pessoas, Atual: a.atual(e, pessoas),
		Msg: q.Get("msg"), Erro: q.Get("erro"), Dados: dados,
		Amb: a.ambienteView(e),
	}
	if pg.Atual != nil && nav != "" {
		pg.Notif = a.pendencias(pg.Atual.Id).Qtd()
	}
	var buf bytes.Buffer
	if err := a.paginas[pagina].ExecuteTemplate(&buf, "layout", pg); err != nil {
		return err
	}
	return e.HTML(http.StatusOK, buf.String())
}

func (a *App) partial(e *core.RequestEvent, nome string, dados any) error {
	var buf bytes.Buffer
	if err := a.paginas["_partials"].ExecuteTemplate(&buf, nome, dados); err != nil {
		return err
	}
	return e.HTML(http.StatusOK, buf.String())
}

func ehHtmx(e *core.RequestEvent) bool { return e.Request.Header.Get("HX-Request") != "" }

// voltar redireciona com mensagem (?msg= ou ?erro=).
func voltar(e *core.RequestEvent, destino, chave, texto string) error {
	if texto != "" {
		u, _ := url.Parse(destino)
		q := u.Query()
		q.Set(chave, texto)
		u.RawQuery = q.Encode()
		destino = u.String()
	}
	if ehHtmx(e) {
		e.Response.Header().Set("HX-Redirect", destino)
		return e.NoContent(http.StatusNoContent)
	}
	return e.Redirect(http.StatusSeeOther, destino)
}

func ok(e *core.RequestEvent, destino, msg string) error   { return voltar(e, destino, "msg", msg) }
func erro(e *core.RequestEvent, destino, msg string) error { return voltar(e, destino, "erro", msg) }

// erroHtmx mostra um alerta sem trocar o conteúdo (usado em ações htmx).
func erroHtmx(e *core.RequestEvent, msg string) error {
	e.Response.Header().Set("HX-Reswap", "none")
	e.Response.Header().Set("HX-Trigger", `{"erro":`+jsonString(msg)+`}`)
	return e.NoContent(http.StatusOK)
}

func jsonString(s string) string {
	var b bytes.Buffer
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			if r < 0x20 || r > 0x7e {
				b.WriteString(`\u` + string("0123456789abcdef"[r>>12&0xF]) + string("0123456789abcdef"[r>>8&0xF]) + string("0123456789abcdef"[r>>4&0xF]) + string("0123456789abcdef"[r&0xF]))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
