package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// prism usa Prism Launcher: crea una instancia "codecraft-iii" y la abre
// directo al server con --launch y --server. Si el jugador no tiene Prism,
// se baja la versión portable oficial a %APPDATA%\CodeCraft III\Prism.
type prism struct{}

const idInstanciaPrism = "codecraft-iii"

func (p *prism) ID() string     { return "prism" }
func (p *prism) Nombre() string { return "Prism Launcher" }

func carpetaPrismPropio() string { return filepath.Join(carpetaBase(), "Prism") }

// prismDelJugador busca un Prism ya instalado. Devuelve el .exe y la carpeta de datos.
func prismDelJugador() (exe, datos string) {
	cfg, _ := os.UserConfigDir()
	datos = filepath.Join(cfg, "PrismLauncher")
	for _, c := range rutasPrism() {
		if existe(c) {
			exe = c
			break
		}
	}
	if exe == "" {
		// Instalado en otro disco o carpeta: se busca por sus accesos directos.
		exe = exeEnAccesos("prismlauncher.exe", "")
	}
	if exe != "" {
		// Prism portable: los datos viven junto al .exe.
		if existe(filepath.Join(filepath.Dir(exe), "portable.txt")) {
			datos = filepath.Dir(exe)
		}
	}
	return exe, datos
}

func (p *prism) Detectar() Deteccion {
	d := Deteccion{ID: p.ID(), Nombre: p.Nombre()}
	if exe, _ := prismDelJugador(); exe != "" {
		d.Encontrado = true
		d.Detalle = "Encontrado · directo al server"
	} else if existe(filepath.Join(carpetaPrismPropio(), "prismlauncher.exe")) {
		d.Encontrado = true
		d.Detalle = "Instalado por CodeCraft III"
	} else {
		d.Detalle = "No encontrado"
	}
	return d
}

func (p *prism) rutas(e *Estado) (exe, datos string) {
	if e.PrismPropio {
		return filepath.Join(carpetaPrismPropio(), "prismlauncher.exe"), carpetaPrismPropio()
	}
	return prismDelJugador()
}

// carpetaInstancias lee InstanceDir de prismlauncher.cfg.
func carpetaInstancias(datos string) string {
	dir := "instances"
	if f, err := os.Open(filepath.Join(datos, "prismlauncher.cfg")); err == nil {
		s := bufio.NewScanner(f)
		for s.Scan() {
			if v, ok := strings.CutPrefix(s.Text(), "InstanceDir="); ok && strings.TrimSpace(v) != "" {
				dir = strings.TrimSpace(v)
			}
		}
		f.Close()
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(datos, dir)
	}
	return dir
}

func (p *prism) Preparar(m Manifiesto, e *Estado, avisar func(string)) (string, bool, error) {
	exe, datos := prismDelJugador()
	if exe == "" || e.PrismPropio {
		avisar("Prism Launcher (portable)")
		if err := instalarPrismPortable(); err != nil {
			return "", false, fmt.Errorf("no se pudo instalar Prism Launcher: %w", err)
		}
		e.PrismPropio = true
		exe, datos = p.rutas(e)
	}
	e.RutaPrism = exe

	avisar("Instancia CodeCraft III")
	inst := filepath.Join(carpetaInstancias(datos), idInstanciaPrism)
	juego := filepath.Join(inst, "minecraft")
	if existe(filepath.Join(inst, ".minecraft")) {
		juego = filepath.Join(inst, ".minecraft")
	}
	if err := os.MkdirAll(juego, 0o755); err != nil {
		return "", false, err
	}
	// Ícono propio
	os.MkdirAll(filepath.Join(datos, "icons"), 0o755)
	os.WriteFile(filepath.Join(datos, "icons", "codecraft_iii.png"), iconoPNG, 0o644)

	cfg := []string{
		"[General]",
		"ConfigVersion=1.2",
		"InstanceType=OneSix",
		"name=CodeCraft III",
		"iconKey=codecraft_iii",
		"OverrideMemory=true",
		fmt.Sprintf("MaxMemAlloc=%d", e.RAM),
		"MinMemAlloc=512",
		"notes=Instalada por el instalador de CodeCraft III. No cambies los mods a mano: usa Reparar.",
	}
	if m.Servidor.Direccion != "" {
		cfg = append(cfg, "JoinServerOnLaunch=true", "JoinServerOnLaunchAddress="+m.Servidor.Direccion)
	}
	if err := escribirSeguro(filepath.Join(inst, "instance.cfg"), []byte(strings.Join(cfg, "\r\n")+"\r\n")); err != nil {
		return "", false, err
	}
	pack := map[string]any{
		"formatVersion": 1,
		"components": []map[string]any{
			{"uid": "net.minecraft", "version": m.Minecraft, "important": true},
			{"uid": "net.fabricmc.intermediary", "version": m.Minecraft, "dependencyOnly": true},
			{"uid": "net.fabricmc.fabric-loader", "version": m.Fabric},
		},
	}
	b, _ := json.MarshalIndent(pack, "", "    ")
	if err := escribirSeguro(filepath.Join(inst, "mmc-pack.json"), b); err != nil {
		return "", false, err
	}
	return juego, true, nil
}

func (p *prism) Listo(m Manifiesto, e Estado) bool {
	exe, datos := p.rutas(&e)
	if exe == "" || !existe(exe) || existe(filepath.Join(carpetaPrismPropio(), marcaPrismRoto)) {
		registrar("prism: falta el launcher")
		return false
	}
	if !existe(filepath.Join(carpetaInstancias(datos), idInstanciaPrism, "instance.cfg")) {
		registrar("prism: falta la instancia")
		return false
	}
	return true
}

func (p *prism) Jugar(m Manifiesto, e Estado) error {
	exe, _ := p.rutas(&e)
	if exe == "" || !existe(exe) {
		return fmt.Errorf("no encontramos Prism Launcher. Usa Reparar")
	}
	args := []string{"--launch", idInstanciaPrism}
	if m.Servidor.Direccion != "" {
		args = append(args, "--server", m.Servidor.Direccion)
	}
	if err := lanzar(exe, args...); err != nil {
		return err
	}
	if !esperarProceso(15*time.Second, "prismlauncher.exe") {
		registrar("prism: el proceso no apareció")
		if e.PrismPropio {
			// La próxima reparación vuelve a bajar Prism.
			os.WriteFile(filepath.Join(carpetaPrismPropio(), marcaPrismRoto), nil, 0o644)
		}
		return fmt.Errorf("Prism Launcher no se abrió. Usa Reparar y vuelve a intentar")
	}
	return nil
}

// Archivo que marca un Prism propio que no abrió y hay que volver a bajar.
const marcaPrismRoto = "codecraft-reinstalar.txt"

func (p *prism) Quitar(e Estado) (string, error) {
	if e.PrismPropio {
		cerrarProceso("prismlauncher.exe")
		return "", os.RemoveAll(carpetaPrismPropio())
	}
	_, datos := prismDelJugador()
	return "", os.RemoveAll(filepath.Join(carpetaInstancias(datos), idInstanciaPrism))
}

// instalarPrismPortable baja el .zip portable de la última versión de Prism
// desde GitHub y lo deja en carpetaPrismPropio().
func instalarPrismPortable() error {
	dest := carpetaPrismPropio()
	marca := filepath.Join(dest, marcaPrismRoto)
	if existe(filepath.Join(dest, "prismlauncher.exe")) && !existe(marca) {
		return nil
	}
	if tienda() {
		// La versión de la Store no instala programas de otros: se abre la
		// página oficial de Prism para que el jugador lo instale.
		abrirURL("https://prismlauncher.org/download/windows/")
		return fmt.Errorf("instala Prism Launcher desde la página que se abrió y vuelve a apretar Instalar (o elige otro launcher)")
	}
	url, err := urlPrismPortable()
	if err != nil {
		return err
	}
	registrar("prism: bajando %s", url)
	z, err := bajar(url)
	if err != nil {
		return err
	}
	// Se descomprime encima: las instancias y la configuración se mantienen.
	if err := descomprimir(z, dest); err != nil {
		return err
	}
	os.Remove(marca)
	// Prism en español, que baje Java solo y sin preguntar por estadísticas.
	cfg := "[General]\r\nLanguage=es_ES\r\nAutomaticJavaDownload=true\r\nAutomaticJavaSwitch=true\r\nAnalytics=false\r\nAnalyticsSeen=2\r\nApplicationTheme=dark\r\n"
	if !existe(filepath.Join(dest, "prismlauncher.cfg")) {
		os.WriteFile(filepath.Join(dest, "prismlauncher.cfg"), []byte(cfg), 0o644)
	}
	return nil
}

// urlPrismPortable busca el .zip portable de la última versión de Prism.
// En PCs x64 se prefiere la versión MinGW, que no necesita tener instalado
// Visual C++ Redistributable.
func urlPrismPortable() (string, error) {
	tipos := []string{"MinGW-w64-Portable", "MSVC-Portable"}
	if runtime.GOARCH == "arm64" {
		tipos = []string{"MSVC-arm64-Portable"}
	}
	if b, err := bajar("https://api.github.com/repos/PrismLauncher/PrismLauncher/releases/latest"); err == nil {
		var rel struct {
			Assets []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		if json.Unmarshal(b, &rel) == nil {
			for _, t := range tipos {
				for _, a := range rel.Assets {
					if strings.Contains(a.Name, "Windows-"+t+"-") && strings.HasSuffix(a.Name, ".zip") {
						return a.URL, nil
					}
				}
			}
		}
	} else {
		registrar("prism: la API de GitHub falló (%v), uso la página de releases", err)
	}
	// Respaldo si la API de GitHub limita (muchos jugadores con la misma IP):
	// la página releases/latest redirige a la etiqueta de la última versión.
	tag, err := ultimaEtiqueta("https://github.com/PrismLauncher/PrismLauncher/releases/latest")
	if err != nil {
		return "", fmt.Errorf("no se pudo averiguar la última versión de Prism: %w", err)
	}
	return fmt.Sprintf("https://github.com/PrismLauncher/PrismLauncher/releases/download/%s/PrismLauncher-Windows-%s-%s.zip", tag, tipos[0], tag), nil
}

func ultimaEtiqueta(url string) (string, error) {
	c := &http.Client{
		Timeout:       20 * time.Second,
		Transport:     clienteHTTP.Transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, _ := http.NewRequest("HEAD", url, nil)
	req.Header.Set("User-Agent", agente())
	r, err := c.Do(req)
	if err != nil {
		return "", err
	}
	r.Body.Close()
	loc := r.Header.Get("Location")
	i := strings.LastIndex(loc, "/tag/")
	if i < 0 {
		return "", fmt.Errorf("respuesta inesperada (HTTP %d)", r.StatusCode)
	}
	return loc[i+5:], nil
}

func descomprimir(datos []byte, dest string) error {
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		return err
	}
	// Si todo viene dentro de una carpeta, se la saltamos.
	prefijo := ""
	if len(zr.File) > 0 {
		primero := strings.SplitN(zr.File[0].Name, "/", 2)[0] + "/"
		todos := true
		for _, f := range zr.File {
			if !strings.HasPrefix(f.Name, primero) {
				todos = false
				break
			}
		}
		if todos && !strings.Contains(strings.TrimSuffix(primero, "/"), ".") {
			prefijo = primero
		}
	}
	destAbs, _ := filepath.Abs(dest)
	for _, f := range zr.File {
		nombre := strings.TrimPrefix(f.Name, prefijo)
		if nombre == "" {
			continue
		}
		ruta := filepath.Join(destAbs, filepath.FromSlash(nombre))
		if !strings.HasPrefix(ruta, destAbs+string(os.PathSeparator)) {
			return fmt.Errorf("zip con ruta inválida: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(ruta, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(ruta), 0o755)
		r, err := f.Open()
		if err != nil {
			return err
		}
		w, err := os.Create(ruta)
		if err != nil {
			r.Close()
			return err
		}
		_, err = io.Copy(w, r)
		r.Close()
		w.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
