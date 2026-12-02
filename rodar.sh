#!/usr/bin/env bash
# Sobe o app no notebook, acessível por quem estiver na mesma rede.
# Uso: ./rodar.sh            (código de acesso padrão: dilda)
#      ACESSO_CODIGO=xyz ./rodar.sh
set -e
cd "$(dirname "$0")"
PORTA="${PORTA:-8090}"
export ACESSO_CODIGO="${ACESSO_CODIGO:-dilda}"

if command -v go >/dev/null; then
  go build -o pedidos-dilda .   # rápido: só recompila o que mudou
fi

IP="$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}')"
echo
echo "  Pedidos Dilda no ar"
echo "  Neste note:      http://localhost:$PORTA"
[ -n "$IP" ] && echo "  Pro pessoal:     http://$IP:$PORTA"
echo "  Pelo nome:       http://$(scutil --get LocalHostName 2>/dev/null || hostname -s).local:$PORTA"
echo "  Código de acesso: $ACESSO_CODIGO"
echo "  (Ctrl+C para desligar)"
echo
exec ./pedidos-dilda serve --http="0.0.0.0:$PORTA" --dir=./pb_data
