// Package web contém as páginas estáticas (índice e overlay), embutidas no binário.
package web

import "embed"

//go:embed board.html index.html overlay.html overlay.js overlay.css control.html settings.html preview.html mocks.js colors.js themes.js themes.css ui.css ui.js
var Files embed.FS
