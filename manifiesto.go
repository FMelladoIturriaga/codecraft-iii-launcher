package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Manifiesto describe todo lo que se instala. Una copia va dentro del .exe
// y la versión al día se baja de la página (URLManifiesto) cada vez que se abre.
type Manifiesto struct {
	Version     string    `json:"version"`     // versión del paquete CodeCraft III
	Minecraft   string    `json:"minecraft"`   // 26.3
	Fabric      string    `json:"fabric"`      // versión de Fabric Loader
	Servidor    Servidor  `json:"servidor"`    // server al que se entra
	Mods        []Archivo `json:"mods"`        // mods obligatorios
	Rendimiento []Archivo `json:"rendimiento"` // mods de rendimiento (opcionales)
	Instalador  *Archivo  `json:"instalador,omitempty"`
	Pagina      string    `json:"pagina"`
	Discord     string    `json:"discord"`
}

type Servidor struct {
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"` // vacío mientras no haya server
}

// Archivo es un archivo que se baja y se verifica con SHA-512.
type Archivo struct {
	ID      string `json:"id"`
	Nombre  string `json:"nombre"`
	Archivo string `json:"archivo"`
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA1    string `json:"sha1"`
	SHA512  string `json:"sha512"`
	Tamano  int64  `json:"tamano"`
}

const URLManifiesto = "https://fmelladoiturriaga.github.io/codecraft-iii-web/descargas/manifiesto.json"

//go:embed recursos/manifiesto.json
var manifiestoInterno []byte

func cargarManifiestoInterno() Manifiesto {
	var m Manifiesto
	if err := json.Unmarshal(manifiestoInterno, &m); err != nil {
		panic("manifiesto interno roto: " + err.Error())
	}
	return m
}

// manifiestoEnLinea baja el manifiesto de la página. Si falla, devuelve error
// y se sigue con el interno.
func manifiestoEnLinea() (Manifiesto, error) {
	var m Manifiesto
	c := http.Client{Timeout: 8 * time.Second}
	req, _ := http.NewRequest("GET", URLManifiesto+"?t="+strconv.FormatInt(time.Now().Unix(), 10), nil)
	req.Header.Set("User-Agent", agente())
	r, err := c.Do(req)
	if err != nil {
		return m, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return m, fmt.Errorf("manifiesto: HTTP %d", r.StatusCode)
	}
	err = json.NewDecoder(r.Body).Decode(&m)
	if err == nil && (m.Minecraft == "" || m.Fabric == "") {
		err = fmt.Errorf("manifiesto incompleto")
	}
	return m, err
}

// mejorManifiesto usa el de la página si es igual o más nuevo que el interno.
func mejorManifiesto() (Manifiesto, bool) {
	interno := cargarManifiestoInterno()
	m, err := manifiestoEnLinea()
	if err != nil || compararVersiones(m.Version, interno.Version) < 0 {
		return interno, false
	}
	return m, true
}

// compararVersiones compara "0.1.10" con "0.1.9" número a número.
func compararVersiones(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(strings.TrimLeft(pa[i], "v"))
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(strings.TrimLeft(pb[i], "v"))
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func agente() string { return "CodeCraftIII-Instalador/" + VersionInstalador }
