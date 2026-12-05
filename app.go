package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App es lo que la ventana (web/) puede llamar desde JavaScript.
type App struct {
	ctx          context.Context
	mu           sync.Mutex
	man          Manifiesto
	enLinea      bool
	desinstalar  bool // se abrió con --desinstalar
	ocupado      bool
	borrar       bool // borrar la carpeta al cerrar
	instalado    bool // este setup terminó de instalar: al cerrar, pasa al launcher
	entregado    bool // ya se abrió el launcher instalado
	jugarAlAbrir bool // se abrió con --jugar (desde "Jugar ahora" del setup)
}

type Opciones struct {
	Launcher    string `json:"launcher"`
	Rendimiento bool   `json:"rendimiento"`
	Escritorio  bool   `json:"escritorio"`
	Servidor    bool   `json:"servidor"`
	RAM         int    `json:"ram"`
}

type InfoInicio struct {
	Modo         string      `json:"modo"` // instalar, launcher, desinstalar
	Version      string      `json:"version"`
	Instalador   string      `json:"instalador"`
	Estado       Estado      `json:"estado"`
	Launchers    []Deteccion `json:"launchers"`
	Carpeta      string      `json:"carpeta"`
	Actualizar   bool        `json:"actualizar"` // hay versión nueva del paquete
	HayServer    bool        `json:"hayServer"`
	RAMTotal     int         `json:"ramTotal"`
	AutoJugar    bool        `json:"autoJugar"` // apretar Jugar apenas abre
	Tienda       bool        `json:"tienda"`    // versión de la Microsoft Store
	NombreLaunch string      `json:"nombreLauncher"`
}

type Progreso struct {
	Texto string   `json:"texto"`
	Hecho []string `json:"hecho"`
	Pct   int      `json:"pct"`
}

func rutaInstalada() string { return filepath.Join(carpetaBase(), "CodeCraft III.exe") }

// corriendoInstalado dice si este es el mini launcher instalado (y no el
// setup descargado). En la versión de la Store siempre lo es.
func corriendoInstalado() bool {
	if tienda() {
		return true
	}
	yo, err := os.Executable()
	if err != nil {
		return false
	}
	a, _ := filepath.EvalSymlinks(yo)
	b, _ := filepath.EvalSymlinks(rutaInstalada())
	return a != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.man = cargarManifiestoInterno()
	os.Remove(rutaInstalada() + ".old")
}

// Inicio decide qué pantalla mostrar. Baja el manifiesto en línea (máx. 8 s).
func (a *App) Inicio() InfoInicio {
	registrarInicio()
	m, enLinea := mejorManifiesto()
	registrar("manifiesto: versión %s (en línea: %v)", m.Version, enLinea)
	a.mu.Lock()
	a.man, a.enLinea = m, enLinea
	a.mu.Unlock()
	e := leerEstado()
	info := InfoInicio{
		Modo:       "instalar",
		Version:    m.Version,
		Instalador: VersionInstalador,
		Estado:     e,
		Carpeta:    carpetaBase(),
		HayServer:  m.Servidor.Direccion != "",
		RAMTotal:   ramTotalMB(),
		Tienda:     tienda(),
	}
	for _, l := range launchers() {
		d := l.Detectar()
		registrar("detectar %s: encontrado=%v (%s)", d.ID, d.Encontrado, d.Detalle)
		info.Launchers = append(info.Launchers, d)
	}
	hay := false
	for _, d := range info.Launchers {
		hay = hay || d.Encontrado
	}
	if !hay {
		// Sin ningún launcher: se ofrece bajar Prism portable.
		for i := range info.Launchers {
			if info.Launchers[i].ID == "prism" {
				info.Launchers[i].Encontrado = true
				info.Launchers[i].Detalle = "No tienes launcher: lo instalamos por ti"
				if tienda() {
					info.Launchers[i].Detalle = "No tienes launcher: te abrimos su página"
				}
			}
		}
	}
	registrar("estado: instalado=%v launcher=%s versión=%s carpeta=%s", e.Instalado, e.Launcher, e.Version, e.CarpetaJuego)
	if e.Instalado {
		info.NombreLaunch = launcherPorID(e.Launcher).Nombre()
		info.Actualizar = compararVersiones(m.Version, e.Version) > 0
		if corriendoInstalado() {
			info.Modo = "launcher"
		}
		if a.desinstalar {
			info.Modo = "desinstalar"
		}
	}
	if corriendoInstalado() && !tienda() {
		// En la Store, Windows actualiza la app y no hay setup que borrar.
		go a.autoActualizarse(m)
		go borrarSetup()
	}
	if corriendoInstalado() {
		a.mu.Lock()
		info.AutoJugar, a.jugarAlAbrir = a.jugarAlAbrir, false
		a.mu.Unlock()
	}
	return info
}

func (a *App) EstadoServer() EstadoServer {
	a.mu.Lock()
	dir := a.man.Servidor.Direccion
	a.mu.Unlock()
	return consultarServer(dir)
}

func modsDeseados(m Manifiesto, e Estado) []Archivo {
	l := append([]Archivo{}, m.Mods...)
	if e.Rendimiento {
		l = append(l, m.Rendimiento...)
	}
	return l
}

// Instalar hace todo: launcher, Fabric, perfil, mods, server, accesos.
// Sirve igual para la primera instalación, Reparar y actualizar.
func (a *App) Instalar(op Opciones) error {
	err := a.instalar(op)
	if err != nil {
		registrar("instalar: ERROR %v", err)
	} else {
		registrar("instalar: ok")
	}
	return err
}

func (a *App) instalar(op Opciones) error {
	a.mu.Lock()
	if a.ocupado {
		a.mu.Unlock()
		return fmt.Errorf("ya hay una instalación en curso")
	}
	a.ocupado = true
	m := a.man
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.ocupado = false; a.mu.Unlock() }()

	e := leerEstado()
	anterior := e
	if op.Launcher != "" {
		e.Launcher = op.Launcher
		e.Rendimiento, e.Escritorio, e.Servidor = op.Rendimiento, op.Escritorio, op.Servidor
		if op.RAM >= 1024 {
			e.RAM = op.RAM
		}
	}
	if e.Launcher == "" {
		e.Launcher = "prism"
	}
	e.Escritorio = true // el acceso directo se crea siempre
	if e.Launcher != "prism" {
		e.PrismPropio = false
	}

	var hecho []string
	mods := modsDeseados(m, e)
	total := len(mods) + 4
	paso := 0
	avisar := func(t string) {
		a.emitir(Progreso{Texto: t, Hecho: hecho, Pct: paso * 100 / total})
	}
	listo := func(t string) {
		paso++
		hecho = append(hecho, t)
		a.emitir(Progreso{Texto: "", Hecho: hecho, Pct: paso * 100 / total})
	}

	// Si cambió de launcher, se borra el perfil viejo.
	if anterior.Instalado && anterior.Launcher != "" && anterior.Launcher != e.Launcher {
		launcherPorID(anterior.Launcher).Quitar(anterior)
		e.Archivos = nil
	}

	l := launcherPorID(e.Launcher)
	registrar("instalar en %s (rendimiento=%v ram=%d)", e.Launcher, e.Rendimiento, e.RAM)
	avisar("Preparando " + l.Nombre())
	carpeta, gestiona, err := l.Preparar(m, &e, avisar)
	if err != nil {
		return err
	}
	e.CarpetaJuego = carpeta
	listo(fmt.Sprintf("%s con Fabric %s para Minecraft %s", l.Nombre(), m.Fabric, m.Minecraft))

	if gestiona {
		dirMods := filepath.Join(carpeta, "mods")
		quedan := map[string]bool{}
		for _, md := range mods {
			quedan[strings.ToLower(md.Archivo)] = true
		}
		for _, viejo := range e.Archivos {
			if !quedan[strings.ToLower(viejo)] {
				os.Remove(filepath.Join(dirMods, viejo))
			}
		}
		e.Archivos = nil
		for i, md := range mods {
			avisar(fmt.Sprintf("%s %s (%d de %d)", md.Nombre, md.Version, i+1, len(mods)))
			if err := asegurarArchivo(dirMods, md); err != nil {
				return err
			}
			e.Archivos = append(e.Archivos, md.Archivo)
			listo(md.Nombre + " " + md.Version)
		}
		configurarMod(carpeta)
		// Español por defecto si es un perfil nuevo.
		opciones := filepath.Join(carpeta, "options.txt")
		if !existe(opciones) {
			os.WriteFile(opciones, []byte("lang:es_es\n"), 0o644)
		}
		if e.Servidor && m.Servidor.Direccion != "" {
			avisar("Server en la lista")
			if err := agregarServidor(filepath.Join(carpeta, "servers.dat"), m.Servidor.Nombre, m.Servidor.Direccion); err != nil {
				return fmt.Errorf("no se pudo agregar el server: %w", err)
			}
		}
	} else {
		for _, md := range mods {
			e.Archivos = append(e.Archivos, md.Archivo)
		}
		paso += len(mods)
		listo("Mods: los instala Modrinth App al importar el perfil")
	}
	listo("Perfil CodeCraft III")

	avisar("Acceso directo")
	var errAcceso error
	if tienda() {
		// La Store ya puso CodeCraft III en el menú Inicio y lo desinstala ella.
		errAcceso = crearAccesoTienda(filepath.Join(carpetaEscritorio(), "CodeCraft III.lnk"))
	} else {
		exe, err := a.copiarme()
		if err != nil {
			return err
		}
		escribirSeguro(filepath.Join(carpetaBase(), "icono.ico"), iconoICO)
		registrarDesinstalador(exe, m.Version)
		errAcceso = crearAccesos(exe, e.Escritorio)
	}
	// Sin acceso directo igual se puede jugar: no se corta la instalación.
	if err := errAcceso; err != nil {
		registrar("acceso directo: ERROR %v", err)
		listo("No se pudo crear el acceso directo: vuelve a abrir este instalador para crearlo")
	} else if e.Escritorio {
		listo("Acceso directo en el escritorio")
	} else {
		listo("Acceso en el menú Inicio")
	}

	e.Instalado = true
	e.Version = m.Version
	if !tienda() {
		anotarSetup(&e)
	}
	if err := guardarEstado(e); err != nil {
		return err
	}
	a.emitir(Progreso{Hecho: hecho, Pct: 100})
	// El setup descargado ya no hace falta: al cerrar esta ventana se pasa
	// al launcher instalado, que lo borra (ver setup.go).
	if !corriendoInstalado() {
		a.mu.Lock()
		a.instalado = true
		a.mu.Unlock()
	}
	return nil
}

// Terminar cierra el setup y abre el launcher instalado: con jugar=true
// muestra su ventana y aprieta Jugar; si no, solo borra el setup sin ventana.
func (a *App) Terminar(jugar bool) error {
	if tienda() {
		// No hay setup: esta misma ventana es el launcher.
		if jugar {
			return a.Jugar()
		}
		runtime.Quit(a.ctx)
		return nil
	}
	arg := "--borrar-setup"
	if jugar {
		arg = "--jugar"
	}
	if err := pasarAlLauncher(arg); err != nil {
		return err
	}
	a.mu.Lock()
	a.entregado = true
	a.mu.Unlock()
	runtime.Quit(a.ctx)
	return nil
}

func (a *App) emitir(p Progreso) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "progreso", p)
	}
}

// copiarme deja una copia de este .exe en la carpeta de CodeCraft III,
// que es la que abre el acceso directo (el mini launcher).
func (a *App) copiarme() (string, error) {
	destino := rutaInstalada()
	if corriendoInstalado() {
		return destino, nil
	}
	yo, err := os.Executable()
	if err != nil {
		return "", err
	}
	org, err := os.Open(yo)
	if err != nil {
		return "", err
	}
	defer org.Close()
	os.MkdirAll(filepath.Dir(destino), 0o755)
	tmp := destino + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, org); err != nil {
		f.Close()
		return "", err
	}
	f.Close()
	// Si el launcher instalado está abierto, Windows deja renombrarlo pero no borrarlo.
	if existe(destino) {
		os.Remove(destino + ".old")
		if err := os.Rename(destino, destino+".old"); err != nil {
			return "", fmt.Errorf("cierra la ventana de CodeCraft III y vuelve a intentar")
		}
	}
	return destino, os.Rename(tmp, destino)
}

// autoActualizarse baja una versión nueva del propio launcher si el
// manifiesto la anuncia. Se usa la próxima vez que se abra.
func (a *App) autoActualizarse(m Manifiesto) {
	ins := m.Instalador
	if ins == nil || ins.URL == "" || compararVersiones(ins.Version, VersionInstalador) <= 0 {
		return
	}
	dir := filepath.Join(carpetaBase(), "nuevo")
	if err := asegurarArchivo(dir, *ins); err != nil {
		return
	}
	destino := rutaInstalada()
	os.Remove(destino + ".old")
	if os.Rename(destino, destino+".old") == nil {
		if os.Rename(filepath.Join(dir, ins.Archivo), destino) != nil {
			os.Rename(destino+".old", destino)
		}
	}
	os.RemoveAll(dir)
}

// Jugar actualiza si hace falta, abre el launcher y cierra esta ventana.
func (a *App) Jugar() error {
	e := leerEstado()
	if !e.Instalado {
		return fmt.Errorf("CodeCraft III no está instalado")
	}
	a.mu.Lock()
	m := a.man
	a.mu.Unlock()
	l := launcherPorID(e.Launcher)
	necesita := compararVersiones(m.Version, e.Version) > 0
	if !necesita && !l.Listo(m, e) {
		necesita = true
	}
	carpeta := e.CarpetaJuego
	if e.Launcher == "modrinth" {
		carpeta = ""
		if p := perfilModrinth(); existe(p) {
			carpeta = p
		}
	}
	if !necesita && carpeta != "" {
		for _, md := range modsDeseados(m, e) {
			if !existe(filepath.Join(carpeta, "mods", md.Archivo)) {
				registrar("jugar: falta %s, reparo", md.Archivo)
				necesita = true
				break
			}
		}
	}
	if necesita {
		if err := a.Instalar(Opciones{}); err != nil {
			return err
		}
		e = leerEstado()
	}
	registrar("jugar con %s", e.Launcher)
	if err := l.Jugar(m, e); err != nil {
		registrar("jugar: ERROR %v", err)
		return err
	}
	go func() {
		time.Sleep(1500 * time.Millisecond)
		runtime.Quit(a.ctx)
	}()
	return nil
}

func (a *App) Reparar() error { return a.Instalar(Opciones{}) }

// Desinstalar borra perfil, mods, accesos y la carpeta de CodeCraft III.
// Con guardar=true copia capturas y opciones a Documentos\CodeCraft III.
func (a *App) Desinstalar(guardar bool) (string, error) {
	e := leerEstado()
	if guardar && e.CarpetaJuego != "" {
		dest := filepath.Join(carpetaDocumentos(), "CodeCraft III (respaldo)")
		copiarCarpeta(filepath.Join(e.CarpetaJuego, "screenshots"), filepath.Join(dest, "screenshots"))
		for _, f := range []string{"options.txt", "servers.dat"} {
			if b, err := os.ReadFile(filepath.Join(e.CarpetaJuego, f)); err == nil {
				os.MkdirAll(dest, 0o755)
				os.WriteFile(filepath.Join(dest, f), b, 0o644)
			}
		}
	}
	aviso := ""
	if e.Launcher != "" {
		var err error
		aviso, err = launcherPorID(e.Launcher).Quitar(e)
		if err != nil {
			return "", fmt.Errorf("no se pudo borrar el perfil: %w", err)
		}
	}
	quitarAccesos()
	quitarRegistro()
	if guardar {
		aviso = strings.TrimSpace(aviso + " Tus capturas y opciones quedaron en Documentos\\CodeCraft III (respaldo).")
	}
	if tienda() {
		// La app de la Store solo la puede quitar Windows.
		aviso = strings.TrimSpace(aviso + " Para quitar también el programa: menú Inicio, clic derecho en CodeCraft III y Desinstalar.")
	}
	a.borrar = true
	return aviso, nil
}

func copiarCarpeta(org, dest string) {
	filepath.Walk(org, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(org, p)
		if b, err := os.ReadFile(p); err == nil {
			os.MkdirAll(filepath.Dir(filepath.Join(dest, rel)), 0o755)
			os.WriteFile(filepath.Join(dest, rel), b, 0o644)
		}
		return nil
	})
}

func (a *App) AbrirCarpetaJuego() {
	e := leerEstado()
	if e.CarpetaJuego != "" {
		abrirArchivo(e.CarpetaJuego)
	}
}

func (a *App) AbrirPagina() {
	a.mu.Lock()
	p := a.man.Pagina
	a.mu.Unlock()
	abrirURL(p)
}

func (a *App) AbrirLauncher() error {
	e := leerEstado()
	if !e.Instalado {
		return nil
	}
	err := a.Jugar()
	return err
}

// AbrirRegistro abre registro.txt en el Bloc de notas.
func (a *App) AbrirRegistro() { abrirArchivo(rutaRegistro()) }

func (a *App) Salir() { runtime.Quit(a.ctx) }

func (a *App) shutdown(ctx context.Context) {
	if a.borrar {
		borrarAlSalir(carpetaBase())
	} else if a.instalado && !a.entregado {
		// Cerró con la X: igual se pasa al launcher para que borre el setup.
		pasarAlLauncher("--borrar-setup")
	}
}

func (a *App) Tamano(ancho, alto int) {
	runtime.WindowSetSize(a.ctx, ancho, alto)
	runtime.WindowCenter(a.ctx)
}

// RepoReleases es donde se publican las versiones (instalador + mod).
const RepoReleases = "FMelladoIturriaga/codecraft-iii-web"

// configurarMod deja config/codecraft.json apuntando a los releases públicos,
// para que el mod avise dentro del juego cuando hay versión nueva.
// Respeta lo que el jugador ya haya cambiado.
func configurarMod(carpeta string) {
	ruta := filepath.Join(carpeta, "config", "codecraft.json")
	cfg := map[string]any{}
	if b, err := os.ReadFile(ruta); err == nil {
		json.Unmarshal(b, &cfg)
	}
	if r, _ := cfg["repositorioGithub"].(string); r == "" {
		cfg["repositorioGithub"] = RepoReleases
	}
	if _, ok := cfg["fuenteActualizaciones"]; !ok {
		cfg["fuenteActualizaciones"] = "github"
	}
	if _, ok := cfg["revisarActualizaciones"]; !ok {
		cfg["revisarActualizaciones"] = true
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	escribirSeguro(ruta, b)
}
