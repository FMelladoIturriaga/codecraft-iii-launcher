package main

// Registro de diagnóstico en %APPDATA%\CodeCraft III\registro.txt.
// Sirve para saber qué detectó el launcher y qué intentó abrir cuando algo falla.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

var muRegistro sync.Mutex

func rutaRegistro() string { return filepath.Join(carpetaBase(), "registro.txt") }

func registrar(formato string, args ...any) {
	muRegistro.Lock()
	defer muRegistro.Unlock()
	ruta := rutaRegistro()
	os.MkdirAll(filepath.Dir(ruta), 0o755)
	if info, err := os.Stat(ruta); err == nil && info.Size() > 256*1024 {
		os.Rename(ruta, ruta+".anterior")
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\r\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(formato, args...))
}

func registrarInicio() {
	registrar("==== CodeCraft III launcher %s (%s/%s) ====", VersionInstalador, runtime.GOOS, runtime.GOARCH)
	yo, _ := os.Executable()
	registrar("ejecutable: %s (instalado: %v, Microsoft Store: %v)", yo, corriendoInstalado(), tienda())
}
