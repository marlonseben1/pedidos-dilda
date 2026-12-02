#!/usr/bin/env bash
# Sobe a produção (8090) e o ambiente de testes (8091) juntos.
# Ctrl+C desliga os dois.
#
# Uso: ./rodar.sh
#      ./rodar.sh --resetar-testes   zera o ambiente de testes (copia catálogo + pessoas da produção)
#      ACESSO_CODIGO=xyz ./rodar.sh
set -e
cd "$(dirname "$0")"
export ACESSO_CODIGO="${ACESSO_CODIGO:-dilda}"

if command -v go >/dev/null; then
  echo "Compilando..."
  go build -o pedidos-dilda .
fi
export SEM_BUILD=1

IP="$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}')"
HOST="${IP:-localhost}"

RESETAR=
[ "$1" = "--resetar-testes" ] && RESETAR=--resetar
./staging.sh $RESETAR > servidor-staging.log 2>&1 &
PID_STAGING=$!
# ao sair (Ctrl+C, erro ou fim da produção), derruba o staging junto
trap 'kill $PID_STAGING 2>/dev/null; wait $PID_STAGING 2>/dev/null' EXIT
trap 'exit 130' INT TERM

echo
echo "  Pedidos Dilda no ar"
echo "  Produção:        http://$HOST:8090"
echo "  Testes:          http://$HOST:8091   (log: servidor-staging.log)"
echo "  Pelo nome:       http://$(scutil --get LocalHostName 2>/dev/null || hostname -s).local:8090"
echo "  Código de acesso: $ACESSO_CODIGO"
echo "  (Ctrl+C para desligar)"
echo

PORTA=8090 DADOS=./pb_data APP_AMBIENTE=producao OUTRO_AMBIENTE_PORTA=8091 ./servidor.sh
