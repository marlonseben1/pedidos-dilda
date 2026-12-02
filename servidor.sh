#!/usr/bin/env bash
# Sobe UMA instância do app (usado pelo rodar.sh e pelo staging.sh).
# Variáveis: PORTA, DADOS, APP_AMBIENTE, OUTRO_AMBIENTE_PORTA, ACESSO_CODIGO, SEM_BUILD
set -e
cd "$(dirname "$0")"
PORTA="${PORTA:-8090}"
DADOS="${DADOS:-./pb_data}"
export ACESSO_CODIGO="${ACESSO_CODIGO:-dilda}"
export APP_AMBIENTE="${APP_AMBIENTE:-producao}"
export OUTRO_AMBIENTE_PORTA="${OUTRO_AMBIENTE_PORTA:-8091}"

if [ -z "$SEM_BUILD" ] && command -v go >/dev/null; then
  go build -o pedidos-dilda .   # rápido: só recompila o que mudou
fi

exec ./pedidos-dilda serve --http="0.0.0.0:$PORTA" --dir="$DADOS"
