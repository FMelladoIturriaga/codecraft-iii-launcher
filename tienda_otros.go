//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

// En Linux se simula la versión de la Store con CODECRAFT_TIENDA=1.
func tienda() bool { return os.Getenv("CODECRAFT_TIENDA") != "" }

func crearAccesoTienda(lnk string) error {
	os.MkdirAll(filepath.Dir(lnk), 0o755)
	return os.WriteFile(lnk, []byte("shell:AppsFolder\\CodeCraftIII!App"), 0o644)
}
