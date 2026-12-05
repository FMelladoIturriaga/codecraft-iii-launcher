//go:build !windows

package main

// Versión de prueba para Linux: no abre nada real, así se puede probar la
// lógica de instalación en una carpeta temporal.

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func rutasPrism() []string                        { return []string{os.Getenv("CODECRAFT_PRISM")} }
func rutaLauncherOficial() string                 { return "" }
func abrirLauncherOficial() error                 { fmt.Println("[prueba] abrir launcher oficial"); return nil }
func rutaModrinthApp() string                     { return "" }
func abrirModrinthApp(...string) error            { fmt.Println("[prueba] abrir Modrinth App"); return nil }
func abrirMrpack(r string) error                  { return abrirArchivo(r) }
func exeEnAccesos(string, string) string          { return "" }
func abrirArchivo(r string) error                 { fmt.Println("[prueba] abrir", r); return nil }
func abrirURL(u string) error                     { return abrirArchivo(u) }
func cerrarProceso(string)                        {}
func ramTotalMB() int                             { return 16384 }
func carpetaEscritorio() string                   { return filepath.Join(carpetaBase(), "..", "Escritorio") }
func carpetaDocumentos() string                   { return filepath.Join(carpetaBase(), "..", "Documentos") }
func quitarAccesos()                              { os.Remove(filepath.Join(carpetaEscritorio(), "CodeCraft III.lnk")) }
func quitarRegistro()                             {}
func borrarAlSalir(c string)                      { os.RemoveAll(c) }
func registrarDesinstalador(string, string) error { return nil }
func lanzar(exe string, args ...string) error {
	fmt.Println("[prueba] lanzar", exe, args)
	return nil
}
func crearAccesos(exe string, escritorio bool) error {
	if escritorio {
		os.MkdirAll(carpetaEscritorio(), 0o755)
		return os.WriteFile(filepath.Join(carpetaEscritorio(), "CodeCraft III.lnk"), []byte(exe), 0o644)
	}
	return nil
}

func hayLauncherOficial() bool { return os.Getenv("CODECRAFT_OFICIAL") != "" }

func esperarProceso(time.Duration, ...string) bool { return true }
