package main

import (
	"log"
	"os"
	"time"
	_ "time/tzdata" // fuso horário embutido (o container não tem tzdata)

	"pedidos-dilda/internal/app"
	_ "pedidos-dilda/migrations"
)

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
	a := app.New(app.Config{
		CodigoAcesso: os.Getenv("ACESSO_CODIGO"),
		CidadePix:    env("PIX_CIDADE", "BRASIL"),
		Fuso:         fuso,
		Ambiente:     env("APP_AMBIENTE", "producao"),
		OutraPorta:   os.Getenv("OUTRO_AMBIENTE_PORTA"),
	})
	if err := a.Start(); err != nil {
		log.Fatal(err)
	}
}
