// Heart is derived from Seanime by 5rahim (GPL-3.0). See NOTICE.md and LICENSE.
package main

import (
	"embed"
	"heart/internal/server"
)

//go:embed all:web
var WebFS embed.FS

//go:embed internal/icon/logo.png
var embeddedLogo []byte

func main() {
	server.StartServer(WebFS, embeddedLogo)
}
