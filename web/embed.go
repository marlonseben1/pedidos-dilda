// Package web guarda templates e arquivos estáticos, embutidos no binário.
package web

import "embed"

//go:embed templates static
var Assets embed.FS
