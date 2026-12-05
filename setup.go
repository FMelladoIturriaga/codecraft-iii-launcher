package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// El setup descargado no se borra a sí mismo (eso lo hacen con trucos de
// cmd los virus, y los antivirus lo miran feo). Al terminar, el setup abre
// el launcher instalado y se cierra; el launcher borra el setup como
// cualquier programa borra un archivo.

// SetupDescargado es el setup que hay que borrar, con su tamaño y fecha
// para no borrar otro archivo que haya quedado con el mismo nombre.
type SetupDescargado struct {
	Ruta   string `json:"ruta"`
	Tamano int64  `json:"tamano"`
	Fecha  int64  `json:"fecha"`
}

// anotarSetup guarda en el estado cuál es este setup (si no es el launcher instalado).
func anotarSetup(e *Estado) {
	if corriendoInstalado() {
		return
	}
	yo, err := os.Executable()
	if err != nil {
		return
	}
	if info, err := os.Stat(yo); err == nil {
		e.Setup = &SetupDescargado{Ruta: yo, Tamano: info.Size(), Fecha: info.ModTime().Unix()}
	}
}

var unaVezSetup sync.Once

// borrarSetup lo llama el launcher instalado al abrir (una sola vez).
func borrarSetup() {
	unaVezSetup.Do(func() {
		if !corriendoInstalado() {
			return
		}
		e := leerEstado()
		s := e.Setup
		if s == nil {
			return
		}
		e.Setup = nil
		guardarEstado(e)
		yo, _ := os.Executable()
		quitarSetup(*s, yo)
	})
}

// quitarSetup espera a que el setup se cierre (hasta 30 s) y lo borra, solo
// si es un .exe distinto de este y sigue con el mismo tamaño y fecha.
func quitarSetup(s SetupDescargado, yo string) bool {
	if s.Ruta == "" || strings.EqualFold(filepath.Clean(s.Ruta), filepath.Clean(yo)) || !strings.EqualFold(filepath.Ext(s.Ruta), ".exe") {
		return false
	}
	for i := 0; i < 60; i++ {
		info, err := os.Stat(s.Ruta)
		if err != nil {
			return false // ya no está
		}
		if info.Size() != s.Tamano || info.ModTime().Unix() != s.Fecha {
			registrar("setup: %s cambió, no lo borro", s.Ruta)
			return false
		}
		if os.Remove(s.Ruta) == nil {
			registrar("setup borrado: %s", s.Ruta)
			return true
		}
		time.Sleep(500 * time.Millisecond) // el setup todavía se está cerrando
	}
	registrar("setup: no se pudo borrar %s", s.Ruta)
	return false
}

// pasarAlLauncher abre el launcher instalado (que borra el setup) con los
// argumentos dados. --borrar-setup lo abre sin ventana, solo para borrar.
func pasarAlLauncher(args ...string) error {
	return lanzar(rutaInstalada(), args...)
}
