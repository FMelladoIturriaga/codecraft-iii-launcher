package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// modrinth arma un .mrpack (formato oficial de Modrinth) y se lo pasa a
// Modrinth App para que lo importe. No se toca su base de datos.
// Cuando el perfil ya existe, los mods se actualizan directo en su carpeta.
type modrinth struct{}

func (r *modrinth) ID() string     { return "modrinth" }
func (r *modrinth) Nombre() string { return "Modrinth App" }

func carpetaModrinth() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, "ModrinthApp")
}

// perfilModrinth es la carpeta del perfil importado. Modrinth App puede
// llamarlo "CodeCraft III (1)" o el jugador renombrarlo, así que se busca
// el perfil que tenga nuestra config/codecraft.json.
func perfilModrinth() string {
	base := filepath.Join(carpetaModrinth(), "profiles")
	exacto := filepath.Join(base, "CodeCraft III")
	if existe(exacto) {
		return exacto
	}
	entradas, _ := os.ReadDir(base)
	for _, en := range entradas {
		if en.IsDir() && existe(filepath.Join(base, en.Name(), "config", "codecraft.json")) {
			return filepath.Join(base, en.Name())
		}
	}
	return exacto
}

func rutaMrpack() string { return filepath.Join(carpetaBase(), "CodeCraft III.mrpack") }

func (r *modrinth) Detectar() Deteccion {
	d := Deteccion{ID: r.ID(), Nombre: r.Nombre()}
	if existe(carpetaModrinth()) || rutaModrinthApp() != "" {
		d.Encontrado = true
		d.Detalle = "Encontrado"
	} else {
		d.Detalle = "No encontrado"
	}
	return d
}

func (r *modrinth) Preparar(m Manifiesto, e *Estado, avisar func(string)) (string, bool, error) {
	if existe(perfilModrinth()) {
		// Ya importado: se gestiona como una carpeta normal.
		return perfilModrinth(), true, nil
	}
	avisar("Paquete para Modrinth App")
	if err := crearMrpack(m, *e); err != nil {
		return "", false, err
	}
	if err := abrirMrpack(rutaMrpack()); err != nil {
		return "", false, err
	}
	return perfilModrinth(), false, nil
}

func crearMrpack(m Manifiesto, e Estado) error {
	type archivoIdx struct {
		Path      string            `json:"path"`
		Hashes    map[string]string `json:"hashes"`
		Env       map[string]string `json:"env"`
		Downloads []string          `json:"downloads"`
		FileSize  int64             `json:"fileSize"`
	}
	idx := map[string]any{
		"formatVersion": 1,
		"game":          "minecraft",
		"versionId":     m.Version,
		"name":          "CodeCraft III",
		"summary":       "Perfil oficial del server CodeCraft III",
		"dependencies":  map[string]string{"minecraft": m.Minecraft, "fabric-loader": m.Fabric},
	}
	var archivos []archivoIdx
	var internos []Archivo
	for _, a := range modsDeseados(m, e) {
		if !descargaPermitidaMrpack(a.URL) {
			internos = append(internos, a)
			continue
		}
		archivos = append(archivos, archivoIdx{
			Path:      "mods/" + a.Archivo,
			Hashes:    map[string]string{"sha1": a.SHA1, "sha512": a.SHA512},
			Env:       map[string]string{"client": "required", "server": "unsupported"},
			Downloads: []string{a.URL},
			FileSize:  a.Tamano,
		})
	}
	idx["files"] = archivos

	os.MkdirAll(carpetaBase(), 0o755)
	f, err := os.Create(rutaMrpack())
	if err != nil {
		return err
	}
	defer f.Close()
	z := zip.NewWriter(f)
	w, _ := z.Create("modrinth.index.json")
	json.NewEncoder(w).Encode(idx)
	for _, a := range internos {
		tmp := filepath.Join(os.TempDir(), "codecraft-mrpack")
		if err := asegurarArchivo(tmp, a); err != nil {
			return err
		}
		b, _ := os.ReadFile(filepath.Join(tmp, a.Archivo))
		w, _ := z.Create("overrides/mods/" + a.Archivo)
		w.Write(b)
	}
	{
		tmp := filepath.Join(os.TempDir(), "codecraft-config")
		os.RemoveAll(tmp)
		configurarMod(tmp)
		b, _ := os.ReadFile(filepath.Join(tmp, "config", "codecraft.json"))
		w, _ := z.Create("overrides/config/codecraft.json")
		w.Write(b)
	}
	if e.Servidor && m.Servidor.Direccion != "" {
		tmp := filepath.Join(os.TempDir(), "codecraft-servers.dat")
		os.Remove(tmp)
		if agregarServidor(tmp, m.Servidor.Nombre, m.Servidor.Direccion) == nil {
			b, _ := os.ReadFile(tmp)
			w, _ := z.Create("overrides/servers.dat")
			w.Write(b)
		}
	}
	return z.Close()
}

// Listo: si el perfil todavía no se importa, Jugar vuelve a ofrecer el paquete.
func (r *modrinth) Listo(m Manifiesto, e Estado) bool { return true }

// Modrinth App solo baja archivos de estos dominios; lo demás va dentro del .mrpack.
func descargaPermitidaMrpack(u string) bool {
	for _, d := range []string{"https://cdn.modrinth.com/", "https://github.com/", "https://raw.githubusercontent.com/", "https://gitlab.com/"} {
		if strings.HasPrefix(u, d) {
			return true
		}
	}
	return false
}

func (r *modrinth) Jugar(m Manifiesto, e Estado) error {
	if !existe(perfilModrinth()) {
		// Todavía no lo importa (o lo borró): se vuelve a ofrecer el paquete.
		if !existe(rutaMrpack()) {
			if err := crearMrpack(m, e); err != nil {
				return err
			}
		}
		return abrirMrpack(rutaMrpack())
	}
	return abrirModrinthApp()
}

func (r *modrinth) Quitar(e Estado) (string, error) {
	os.Remove(rutaMrpack())
	if existe(perfilModrinth()) {
		return "En Modrinth App, borra el perfil \"CodeCraft III\" (clic derecho > Eliminar).", nil
	}
	return "", nil
}
