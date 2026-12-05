package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// oficial instala Fabric igual que el instalador de Fabric: una versión
// fabric-loader-X-MC en versions/ y un perfil en launcher_profiles.json con
// su propia carpeta de juego.
type oficial struct{}

const idPerfilOficial = "codecraft-iii"

func (o *oficial) ID() string     { return "oficial" }
func (o *oficial) Nombre() string { return "Launcher oficial" }

func carpetaMinecraft() string {
	d, _ := os.UserConfigDir()
	return filepath.Join(d, ".minecraft")
}

func (o *oficial) Detectar() Deteccion {
	d := Deteccion{ID: o.ID(), Nombre: o.Nombre()}
	// Ojo: otros launchers también crean launcher_profiles.json, así que
	// solo cuenta si el launcher oficial está instalado de verdad.
	if hayLauncherOficial() {
		d.Encontrado = true
		d.Detalle = "Encontrado"
	} else {
		d.Detalle = "No encontrado"
	}
	return d
}

// archivosPerfiles devuelve los archivos de perfiles del launcher oficial
// que existen. El de la Microsoft Store / app Xbox puede usar
// launcher_profiles_microsoft_store.json; se escribe en los dos, como hace
// el instalador de Fabric. Si no hay ninguno (el launcher nunca se abrió),
// se crea launcher_profiles.json vacío y el launcher lo toma al abrir.
func archivosPerfiles(crear bool) []string {
	mc := carpetaMinecraft()
	var r []string
	for _, n := range []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json"} {
		if p := filepath.Join(mc, n); existe(p) {
			r = append(r, p)
		}
	}
	if len(r) == 0 && crear {
		p := filepath.Join(mc, "launcher_profiles.json")
		registrar("oficial: no hay launcher_profiles.json, lo creo")
		if escribirSeguro(p, []byte(`{"profiles":{},"settings":{},"version":3}`)) == nil {
			r = append(r, p)
		}
	}
	return r
}

// editarPerfiles aplica cambio a la lista de perfiles de cada archivo.
func editarPerfiles(crear bool, cambio func(lista map[string]any)) error {
	archivos := archivosPerfiles(crear)
	if len(archivos) == 0 && crear {
		return fmt.Errorf("no se pudo crear el archivo de perfiles del launcher oficial")
	}
	for _, ruta := range archivos {
		b, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		var raiz map[string]any
		if err := json.Unmarshal(b, &raiz); err != nil {
			// Dañado: se guarda una copia y se parte de cero (el launcher hace lo mismo).
			registrar("oficial: %s dañado (%v), lo rehago", ruta, err)
			os.WriteFile(ruta+".danado-codecraft", b, 0o644)
			raiz = map[string]any{"settings": map[string]any{}, "version": 3}
		} else {
			os.WriteFile(ruta+".respaldo-codecraft", b, 0o644)
		}
		lista, _ := raiz["profiles"].(map[string]any)
		if lista == nil {
			lista = map[string]any{}
		}
		cambio(lista)
		raiz["profiles"] = lista
		salida, _ := json.MarshalIndent(raiz, "", "  ")
		if err := escribirSeguro(ruta, salida); err != nil {
			return err
		}
	}
	return nil
}

func idVersionFabric(m Manifiesto) string {
	return fmt.Sprintf("fabric-loader-%s-%s", m.Fabric, m.Minecraft)
}

func (o *oficial) Preparar(m Manifiesto, e *Estado, avisar func(string)) (string, bool, error) {
	mc := carpetaMinecraft()
	if !hayLauncherOficial() {
		return "", false, fmt.Errorf("no encontramos el launcher oficial de Minecraft en este PC. Elige Prism Launcher")
	}
	// 1. Versión de Fabric
	avisar(fmt.Sprintf("Fabric %s para Minecraft %s", m.Fabric, m.Minecraft))
	idVersion := idVersionFabric(m)
	dirVersion := filepath.Join(mc, "versions", idVersion)
	jsonVersion := filepath.Join(dirVersion, idVersion+".json")
	if !existe(jsonVersion) {
		url := fmt.Sprintf("https://meta.fabricmc.net/v2/versions/loader/%s/%s/profile/json", m.Minecraft, m.Fabric)
		b, err := bajar(url)
		if err != nil {
			return "", false, fmt.Errorf("no se pudo bajar Fabric: %w", err)
		}
		var prueba map[string]any
		if json.Unmarshal(b, &prueba) != nil || prueba["id"] != idVersion {
			return "", false, fmt.Errorf("Fabric respondió algo raro para %s", idVersion)
		}
		if err := escribirSeguro(jsonVersion, b); err != nil {
			return "", false, err
		}
	}
	// El launcher espera un .jar aunque esté vacío (igual que el instalador de Fabric).
	if jar := filepath.Join(dirVersion, idVersion+".jar"); !existe(jar) {
		os.WriteFile(jar, nil, 0o644)
	}

	// 2. Perfil
	avisar("Perfil CodeCraft III")
	juego := filepath.Join(carpetaBase(), "juego")
	os.MkdirAll(juego, 0o755)
	ahora := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	err := editarPerfiles(true, func(lista map[string]any) {
		p, _ := lista[idPerfilOficial].(map[string]any)
		if p == nil {
			p = map[string]any{"created": ahora}
		}
		p["name"] = "CodeCraft III"
		p["type"] = "custom"
		p["lastVersionId"] = idVersion
		p["gameDir"] = juego
		p["lastUsed"] = ahora
		p["icon"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(iconoPNG)
		p["javaArgs"] = fmt.Sprintf("-Xmx%dM -Xms512M -XX:+UseG1GC -XX:+ParallelRefProcEnabled -XX:MaxGCPauseMillis=200", e.RAM)
		lista[idPerfilOficial] = p
	})
	if err != nil {
		return "", false, err
	}
	return juego, true, nil
}

// Listo dice si el perfil y la versión de Fabric siguen ahí.
func (o *oficial) Listo(m Manifiesto, e Estado) bool {
	if !existe(filepath.Join(carpetaMinecraft(), "versions", idVersionFabric(m), idVersionFabric(m)+".json")) {
		registrar("oficial: falta la versión de Fabric")
		return false
	}
	for _, ruta := range archivosPerfiles(false) {
		b, _ := os.ReadFile(ruta)
		var raiz struct {
			Profiles map[string]json.RawMessage `json:"profiles"`
		}
		if json.Unmarshal(b, &raiz) != nil || raiz.Profiles[idPerfilOficial] == nil {
			registrar("oficial: falta el perfil en %s", filepath.Base(ruta))
			return false
		}
	}
	return true
}

func (o *oficial) Jugar(m Manifiesto, e Estado) error {
	// Marcar el perfil como el último usado para que el launcher lo deje elegido.
	editarPerfiles(false, func(lista map[string]any) {
		if p, ok := lista[idPerfilOficial].(map[string]any); ok {
			p["lastUsed"] = time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		}
	})
	return abrirLauncherOficial()
}

func (o *oficial) Quitar(e Estado) (string, error) {
	version := ""
	err := editarPerfiles(false, func(lista map[string]any) {
		if p, ok := lista[idPerfilOficial].(map[string]any); ok {
			if v, _ := p["lastVersionId"].(string); v != "" && version != "-" {
				version = v
			}
		}
		delete(lista, idPerfilOficial)
		// La versión de Fabric se borra solo si ningún otro perfil la usa.
		for _, otro := range lista {
			if o, ok := otro.(map[string]any); ok && o["lastVersionId"] == version {
				version = "-"
			}
		}
	})
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(version, "fabric-loader-") {
		os.RemoveAll(filepath.Join(carpetaMinecraft(), "versions", version))
	}
	return "", nil
}
