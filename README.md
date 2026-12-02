# Pedidos Dilda 🥐

Sistema de pedidos coletivos da Loja Dilda para o pessoal da empresa.

- Catálogo de produtos com **sabores/tipos** (ex.: Elev → Original, Pink Lemonade…), com preço próprio opcional por sabor
- Flag **"em falta"** por produto ou por sabor, visível para todos (atualiza a cada 30 s)
- Pedido por data: cada pessoa adiciona os próprios itens e vê o próprio total
- **Quem paga a loja** é escolhido em cada pedido. Os outros veem o Pix dessa pessoa e recebem um **QR Code / Pix copia e cola já com o valor**
- Checkbox de "já paguei" por pessoa, **resumo pronto para mandar à loja** e exportação **CSV** (por pedido ou por período)
- Estatísticas: gasto por semana, ranking de produtos, ranking de sabores e gasto por pessoa

Não tem login: cada um escolhe quem é no topo da página (fica salvo no navegador). O acesso é protegido por um **código compartilhado** (`ACESSO_CODIGO`).

## Stack

- **Go + [PocketBase](https://pocketbase.io)** usado como biblioteca: banco SQLite, migrações e painel admin em `/_/`
- **Páginas renderizadas no servidor** (`html/template`) + **[htmx](https://htmx.org)** para as interações sem recarregar a página
- Tudo vira **um binário só**. Os dados ficam em `pb_data/data.db`

## Rodar no notebook (mesma rede)

```bash
./rodar.sh                       # código de acesso: dilda
ACESSO_CODIGO=segredo ./rodar.sh # outro código
```

## Variáveis

| Variável        | Padrão              | Para quê                                          |
| --------------- | ------------------- | ------------------------------------------------- |
| `ACESSO_CODIGO` | vazio (sem trava)   | código que o pessoal digita uma vez por navegador |
| `PIX_CIDADE`    | `BRASIL`            | cidade que vai no Pix copia e cola                |
| `APP_FUSO`      | `America/Sao_Paulo` | fuso para a data de "hoje"                        |

## Painel admin

Em `/_/` fica o painel do PocketBase, útil para corrigir dados na mão. Crie o superusuário com:

```bash
./pedidos-dilda superuser upsert voce@exemplo.com UmaSenhaForte --dir=./pb_data
```

## Backup

Os dados ficam todos em `pb_data/`. Basta copiar essa pasta (de preferência com o app parado),
ou usar _Settings → Backups_ no painel admin.

## Estrutura

```
main.go                      lê as variáveis de ambiente e sobe o app
internal/
  app/                       rotas, handlers e telas (sobre o PocketBase)
    app.go                   Config, New() e tabela de rotas
    acesso.go                código de acesso + identificação da pessoa
    dados.go                 leitura do catálogo, pedidos e "em falta"
    handlers_pedidos.go      pedido, carrinho, pagamento, QR
    handlers_cadastros.go    produtos, sabores, pessoas, onboarding
    handlers_stats.go        estatísticas e CSV
    temporizador.go          fechamento automático no horário
    codigo.go                código curto do pedido (#K7Q2XB)
    render.go                templates, mensagens e respostas htmx
  pix/                       BR Code (Pix copia e cola) e formato da chave
  formato/                   R$, datas, preço, texto sem acento
migrations/                  coleções + catálogo inicial
web/                         templates/ e static/, embutidos no binário
```

Testes: `go test ./...`
