#!/usr/bin/env bash
# Interno: sobe o AMBIENTE DE TESTES (porta 8091, dados em pb_data_staging/).
# Chamado pelo ./rodar.sh. Na primeira vez copia catálogo e pessoas da produção.
# --resetar apaga o staging e copia a produção de novo (use ./rodar.sh --resetar-testes).
set -e
cd "$(dirname "$0")"
DADOS=./pb_data_staging
PROD=./pb_data/data.db

if [ "$1" = "--resetar" ]; then
  echo "Apagando $DADOS..."
  rm -rf "$DADOS"
fi

if [ ! -f "$DADOS/data.db" ]; then
  mkdir -p "$DADOS"
  if [ -f "$PROD" ]; then
    echo "Copiando catálogo e pessoas da produção para o staging..."
    # .backup gera uma cópia consistente mesmo com a produção rodando
    sqlite3 "$PROD" ".backup '$DADOS/data.db'"
    sqlite3 "$DADOS/data.db" "PRAGMA foreign_keys=OFF; DELETE FROM pagamentos; DELETE FROM itens; DELETE FROM pedidos; VACUUM;"
  fi
fi

export PORTA="${PORTA:-8091}" DADOS APP_AMBIENTE=staging OUTRO_AMBIENTE_PORTA="${OUTRO_AMBIENTE_PORTA:-8090}"
exec ./servidor.sh
