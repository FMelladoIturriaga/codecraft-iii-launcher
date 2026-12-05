package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Estado es lo que queda guardado en %APPDATA%\CodeCraft III\estado.json.
type Estado struct {
	Instalado    bool             `json:"instalado"`
	Launcher     string           `json:"launcher"` // prism, oficial, modrinth
	Version      string           `json:"version"`
	Rendimiento  bool             `json:"rendimiento"`
	Escritorio   bool             `json:"escritorio"`
	Servidor     bool             `json:"servidor"`
	RAM          int              `json:"ram"` // MB
	PrismPropio  bool             `json:"prismPropio"`
	RutaPrism    string           `json:"rutaPrism"`
	CarpetaJuego string           `json:"carpetaJuego"`
	Archivos     []string         `json:"archivos"`        // mods que puso el instalador
	Setup        *SetupDescargado `json:"setup,omitempty"` // setup que el launcher borra al abrir
}

// carpetaBase es %APPDATA%\CodeCraft III (en Linux ~/.config/CodeCraft III, para probar).
func carpetaBase() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = os.TempDir()
	}
	return filepath.Join(d, "CodeCraft III")
}

func rutaEstado() string { return filepath.Join(carpetaBase(), "estado.json") }

func leerEstado() Estado {
	e := Estado{Rendimiento: true, Escritorio: true, Servidor: true, RAM: ramSugerida()}
	if b, err := os.ReadFile(rutaEstado()); err == nil {
		json.Unmarshal(b, &e)
	}
	return e
}

func guardarEstado(e Estado) error {
	b, _ := json.MarshalIndent(e, "", "  ")
	return escribirSeguro(rutaEstado(), b)
}

// escribirSeguro escribe a .tmp y renombra, creando la carpeta si falta.
func escribirSeguro(ruta string, datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

// ramSugerida: 4 GB si el PC tiene 8 GB o más, si no 3 GB.
func ramSugerida() int {
	total := ramTotalMB()
	switch {
	case total >= 16000:
		return 6144
	case total >= 7500 || total == 0:
		return 4096
	default:
		return 3072
	}
}
