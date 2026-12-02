package app

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/url"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

// ---------- acesso por código compartilhado ----------

const cookieAcesso = "dilda_acesso"
const cookiePessoa = "dilda_pessoa"
const umAno = 365 * 24 * 3600

func (a *App) tokenAcesso() string {
	s := sha256.Sum256([]byte("pedidos-dilda:" + a.codigo))
	return hex.EncodeToString(s[:])
}

func (a *App) exigeAcesso(e *core.RequestEvent) error {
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

func (a *App) entrarForm(e *core.RequestEvent) error {
	return a.render(e, "entrar.html", "Entrar", "", map[string]any{"Volta": e.Request.URL.Query().Get("volta"), "Erro": false})
}

func (a *App) entrar(e *core.RequestEvent) error {
	volta := voltaSegura(e.Request.FormValue("volta"))
	if a.codigo != "" && subtle.ConstantTimeCompare([]byte(e.Request.FormValue("codigo")), []byte(a.codigo)) != 1 {
		time.Sleep(500 * time.Millisecond)
		return a.render(e, "entrar.html", "Entrar", "", map[string]any{"Volta": volta, "Erro": true})
	}
	e.SetCookie(&http.Cookie{Name: cookieAcesso, Value: a.tokenAcesso(), Path: "/", MaxAge: umAno, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return e.Redirect(http.StatusSeeOther, volta)
}

// exigePessoa manda para o onboarding quem ainda não se identificou neste navegador.
func (a *App) exigePessoa(e *core.RequestEvent) error {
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
