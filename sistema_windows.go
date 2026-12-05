//go:build windows

package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const llaveDesinstalar = `Software\Microsoft\Windows\CurrentVersion\Uninstall\CodeCraftIII`

func oculto(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}

func local() string   { return os.Getenv("LOCALAPPDATA") }
func progs() string   { return os.Getenv("ProgramFiles") }
func progs86() string { return os.Getenv("ProgramFiles(x86)") }

// instalacionRegistrada busca InstallLocation en las llaves de desinstalación.
func instalacionRegistrada(contiene string) string {
	for _, raiz := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, base := range []string{`Software\Microsoft\Windows\CurrentVersion\Uninstall`, `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`} {
			k, err := registry.OpenKey(raiz, base, registry.ENUMERATE_SUB_KEYS|registry.READ)
			if err != nil {
				continue
			}
			nombres, _ := k.ReadSubKeyNames(-1)
			k.Close()
			for _, n := range nombres {
				sk, err := registry.OpenKey(raiz, base+`\`+n, registry.READ)
				if err != nil {
					continue
				}
				disp, _, _ := sk.GetStringValue("DisplayName")
				loc, _, _ := sk.GetStringValue("InstallLocation")
				sk.Close()
				if strings.Contains(strings.ToLower(disp), strings.ToLower(contiene)) && loc != "" {
					return strings.Trim(loc, `"`)
				}
			}
		}
	}
	return ""
}

func rutasPrism() []string {
	r := []string{
		filepath.Join(local(), `Programs\PrismLauncher\prismlauncher.exe`),
		filepath.Join(progs(), `PrismLauncher\prismlauncher.exe`),
		filepath.Join(os.Getenv("USERPROFILE"), `scoop\apps\prismlauncher\current\prismlauncher.exe`),
	}
	if loc := instalacionRegistrada("Prism Launcher"); loc != "" {
		r = append([]string{filepath.Join(loc, "prismlauncher.exe")}, r...)
	}
	return r
}

func rutaLauncherOficial() string {
	candidatos := []string{
		filepath.Join(progs86(), `Minecraft Launcher\MinecraftLauncher.exe`),
		filepath.Join(progs(), `Minecraft Launcher\MinecraftLauncher.exe`),
		filepath.Join(local(), `Programs\Minecraft Launcher\MinecraftLauncher.exe`),
	}
	// Launcher de la app Xbox: puede estar en cualquier disco.
	for d := 'C'; d <= 'Z'; d++ {
		candidatos = append(candidatos, string(d)+`:\XboxGames\Minecraft Launcher\Content\Minecraft.exe`)
	}
	if loc := instalacionRegistrada("Minecraft Launcher"); loc != "" {
		candidatos = append([]string{filepath.Join(loc, "MinecraftLauncher.exe")}, candidatos...)
	}
	for _, c := range candidatos {
		if existe(c) {
			return c
		}
	}
	// Instalado en otra carpeta: se busca por sus accesos directos.
	if r := exeEnAccesos("MinecraftLauncher.exe", ""); r != "" {
		return r
	}
	if r := exeEnAccesos("Minecraft.exe", "minecraft launcher"); r != "" {
		return r
	}
	registrar("oficial: no hay .exe en las rutas conocidas")
	return ""
}

// appOficialTienda busca el launcher de Microsoft Store / app Xbox.
// Devuelve "Familia!IdApp" y la carpeta donde está instalado.
func appOficialTienda() (app, carpeta string) {
	out, err := powershell("$p=Get-AppxPackage -Name 'Microsoft.4297127D64EC6' | Select-Object -First 1; if($p){$id=($p|Get-AppxPackageManifest).Package.Applications.Application | Select-Object -First 1 -ExpandProperty Id; $p.PackageFamilyName+'!'+$id; $p.InstallLocation}")
	lineas := strings.Split(strings.ReplaceAll(out, "\r", ""), "\n")
	if err != nil || len(lineas) == 0 || !strings.Contains(lineas[0], "4297127D64EC6") {
		registrar("tienda: sin paquete del launcher oficial (err=%v, salida=%q)", err, out)
		return "", ""
	}
	app = strings.TrimSpace(lineas[0])
	if strings.HasSuffix(app, "!") {
		app = ""
	}
	if len(lineas) > 1 {
		carpeta = strings.TrimSpace(lineas[1])
	}
	registrar("tienda: app=%q carpeta=%q", app, carpeta)
	return app, carpeta
}

func hayLauncherOficial() bool {
	if r := rutaLauncherOficial(); r != "" {
		registrar("oficial: encontrado en %s", r)
		return true
	}
	app, _ := appOficialTienda()
	return app != ""
}

// appMenuInicio busca en el menú Inicio la entrada del launcher de Minecraft
// (Get-StartApps) y devuelve su AppID: es lo mismo que hace el jugador al
// hacer clic ahí, y funciona con el launcher de la app Xbox.
func appMenuInicio() string {
	var mejor string
	for _, a := range escanear().apps {
		nombre := strings.ToLower(a[0])
		if !strings.Contains(nombre, "minecraft") {
			continue
		}
		if strings.Contains(nombre, "launcher") {
			return a[1]
		}
		if mejor == "" && !strings.Contains(nombre, "education") && !strings.Contains(nombre, "dungeons") && !strings.Contains(nombre, "legends") {
			mejor = a[1]
		}
	}
	return mejor
}

// Nombres del proceso del launcher oficial (clásico y de la app Xbox).
var procesosOficial = []string{"MinecraftLauncher.exe", "Minecraft.exe"}

// abrirLauncherOficial prueba varias formas de abrirlo y, después de cada
// una, revisa que el launcher de verdad haya arrancado. Si no, prueba la
// siguiente. Así no depende de cómo lo instaló cada jugador.
func abrirLauncherOficial() error {
	ruta := rutaLauncherOficial()
	xbox := strings.Contains(strings.ToLower(ruta), `\xboxgames\`)
	type intento struct {
		nombre string
		abrir  func() error
	}
	var lista []intento
	if ruta != "" && !xbox {
		lista = append(lista, intento{"exe " + ruta, func() error { return lanzar(ruta) }})
	}
	lista = append(lista,
		intento{"menú Inicio", func() error {
			app := appMenuInicio()
			if app == "" {
				return fmt.Errorf("no está en el menú Inicio")
			}
			registrar("oficial: menú Inicio %s", app)
			if strings.Contains(app, "!") || !strings.Contains(app, `\`) {
				return lanzar("explorer.exe", `shell:AppsFolder\`+app)
			}
			return abrirArchivo(app)
		}},
		intento{"paquete de la tienda", func() error {
			app, _ := appOficialTienda()
			if app == "" {
				return fmt.Errorf("sin paquete")
			}
			return lanzar("explorer.exe", `shell:AppsFolder\`+app)
		}},
		intento{"acceso directo", func() error {
			lnk := accesoA("MinecraftLauncher.exe", "Minecraft.exe")
			if lnk == "" {
				return fmt.Errorf("sin acceso directo")
			}
			registrar("oficial: acceso directo %s", lnk)
			return abrirArchivo(lnk)
		}},
	)
	if xbox {
		lista = append(lista, intento{"exe " + ruta, func() error { return lanzar(ruta) }})
	}
	for _, i := range lista {
		if err := i.abrir(); err != nil {
			registrar("oficial: %s no sirvió: %v", i.nombre, err)
			continue
		}
		if esperarProceso(15*time.Second, procesosOficial...) {
			registrar("oficial: abierto con %s", i.nombre)
			return nil
		}
		registrar("oficial: con %s no apareció el proceso (abiertos con minecraft: %v), pruebo otra forma", i.nombre, procesosCon("minecraft"))
	}
	return fmt.Errorf("no pudimos abrir el launcher oficial. Ábrelo tú como siempre: el perfil CodeCraft III ya está elegido. Si no lo tienes, ve a Opciones y elige otro launcher")
}

func rutaModrinthApp() string {
	r := []string{
		filepath.Join(local(), `Programs\Modrinth App\Modrinth App.exe`),
		filepath.Join(local(), `Modrinth App\Modrinth App.exe`),
		filepath.Join(progs(), `Modrinth App\Modrinth App.exe`),
	}
	if loc := instalacionRegistrada("Modrinth App"); loc != "" {
		r = append([]string{filepath.Join(loc, "Modrinth App.exe")}, r...)
	}
	for _, c := range r {
		if existe(c) {
			return c
		}
	}
	return exeEnAccesos("Modrinth App.exe", "")
}

const procesoModrinth = "Modrinth App.exe"

func abrirModrinthApp(args ...string) error {
	r := rutaModrinthApp()
	if r == "" {
		return fmt.Errorf("no encontramos Modrinth App")
	}
	if err := lanzar(r, args...); err != nil {
		return err
	}
	if !esperarProceso(15*time.Second, procesoModrinth) {
		return fmt.Errorf("Modrinth App no se abrió. Ábrela tú desde el menú Inicio")
	}
	return nil
}

// abrirMrpack se lo pasa a Modrinth App para que lo importe.
func abrirMrpack(ruta string) error {
	if rutaModrinthApp() != "" {
		return abrirModrinthApp(ruta)
	}
	if err := abrirArchivo(ruta); err != nil {
		return err
	}
	if !esperarProceso(15*time.Second, procesoModrinth) {
		return fmt.Errorf("Modrinth App no se abrió. Ábrela y arrastra a su ventana el archivo %s", ruta)
	}
	return nil
}

func abrirArchivo(ruta string) error {
	return oculto(exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", ruta)).Start()
}

func abrirURL(url string) error { return abrirArchivo(url) }

func lanzar(exe string, args ...string) error {
	if tienda() {
		pid, err := lanzarFuera(exe, args...)
		if err == nil {
			registrar("lanzar fuera del paquete %s %v: ok (pid %d)", exe, args, pid)
			return nil
		}
		registrar("lanzar fuera del paquete %s: ERROR %v, pruebo normal", exe, err)
	}
	c := exec.Command(exe, args...)
	c.Dir = filepath.Dir(exe)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200} // DETACHED_PROCESS | NEW_PROCESS_GROUP
	if err := c.Start(); err != nil {
		registrar("lanzar %s %v: ERROR %v", exe, args, err)
		return err
	}
	registrar("lanzar %s %v: ok (pid %d)", exe, args, c.Process.Pid)
	return c.Process.Release()
}

func cerrarProceso(nombre string) {
	oculto(exec.Command("taskkill", "/F", "/IM", nombre)).Run()
}

func ramTotalMB() int {
	type memStatus struct {
		Length, MemoryLoad                        uint32
		TotalPhys, AvailPhys, TotalPageFile       uint64
		AvailPageFile, TotalVirtual, AvailVirtual uint64
		AvailExtendedVirtual                      uint64
	}
	var m memStatus
	m.Length = uint32(unsafe.Sizeof(m))
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")
	if r, _, _ := p.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0
	}
	return int(m.TotalPhys / 1024 / 1024)
}

func psTexto(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func powershell(script string) (string, error) {
	// Salida en UTF-8 para que las rutas con tildes o ñ lleguen bien.
	script = "[Console]::OutputEncoding=[System.Text.Encoding]::UTF8;" + script
	out, err := oculto(exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// carpetaConocida pregunta a Windows por una carpeta del usuario. Funciona
// aunque esté movida a OneDrive u otro disco, o tenga tildes en el nombre.
func carpetaConocida(id *windows.KNOWNFOLDERID, respaldo string) string {
	if s, err := windows.KnownFolderPath(id, 0); err == nil && s != "" {
		return s
	}
	return filepath.Join(os.Getenv("USERPROFILE"), respaldo)
}

func carpetaEscritorio() string { return carpetaConocida(windows.FOLDERID_Desktop, "Desktop") }

func carpetaDocumentos() string { return carpetaConocida(windows.FOLDERID_Documents, "Documents") }

func carpetaMenuInicio() string {
	if s, err := windows.KnownFolderPath(windows.FOLDERID_Programs, 0); err == nil && s != "" {
		return s
	}
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs`)
}

func crearAcceso(lnk, exe string) error {
	icono := filepath.Join(filepath.Dir(exe), "icono.ico")
	s := fmt.Sprintf("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(%s);$s.TargetPath=%s;$s.WorkingDirectory=%s;$s.IconLocation=%s;$s.Description='Jugar CodeCraft III';$s.Save()",
		psTexto(lnk), psTexto(exe), psTexto(filepath.Dir(exe)), psTexto(icono+",0"))
	out, err := powershell(s)
	if err == nil && existe(lnk) {
		os.Remove(strings.TrimSuffix(lnk, ".lnk") + ".url")
		return nil
	}
	// PCs con PowerShell bloqueado (colegios, empresas): acceso .url, que no lo necesita.
	registrar("acceso .lnk falló (%v: %s), uso .url", err, out)
	u := (&url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(exe)}).String()
	contenido := "[InternetShortcut]\r\nURL=" + u + "\r\nIconFile=" + icono + "\r\nIconIndex=0\r\n"
	return os.WriteFile(strings.TrimSuffix(lnk, ".lnk")+".url", []byte(contenido), 0o644)
}

func crearAccesos(exe string, escritorio bool) error {
	os.MkdirAll(carpetaMenuInicio(), 0o755)
	errInicio := crearAcceso(filepath.Join(carpetaMenuInicio(), "CodeCraft III.lnk"), exe)
	if errInicio != nil {
		registrar("acceso en menú Inicio: ERROR %v", errInicio)
	}
	lnk := filepath.Join(carpetaEscritorio(), "CodeCraft III.lnk")
	if escritorio {
		return crearAcceso(lnk, exe)
	}
	os.Remove(lnk)
	return errInicio
}

func quitarAccesos() {
	for _, d := range []string{carpetaEscritorio(), carpetaMenuInicio()} {
		os.Remove(filepath.Join(d, "CodeCraft III.lnk"))
		os.Remove(filepath.Join(d, "CodeCraft III.url"))
	}
}

// registrarDesinstalador hace que CodeCraft III aparezca en
// Configuración > Aplicaciones, con su botón Desinstalar.
func registrarDesinstalador(exe, version string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, llaveDesinstalar, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	k.SetStringValue("DisplayName", "CodeCraft III")
	k.SetStringValue("DisplayVersion", version)
	k.SetStringValue("Publisher", "Asterx Studios")
	k.SetStringValue("DisplayIcon", filepath.Join(filepath.Dir(exe), "icono.ico"))
	k.SetStringValue("InstallLocation", filepath.Dir(exe))
	k.SetStringValue("UninstallString", `"`+exe+`" --desinstalar`)
	k.SetStringValue("URLInfoAbout", "https://fmelladoiturriaga.github.io/codecraft-iii-web/")
	k.SetDWordValue("NoModify", 1)
	k.SetDWordValue("NoRepair", 1)
	return nil
}

func quitarRegistro() { registry.DeleteKey(registry.CURRENT_USER, llaveDesinstalar) }

// borrarAlSalir borra la carpeta cuando este programa ya se cerró
// (Windows no deja borrar un .exe que está corriendo).
func borrarAlSalir(carpeta string) {
	c := exec.Command("cmd.exe")
	// Línea de comandos tal cual: cmd no entiende las comillas escapadas que pone Go.
	c.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000 | 0x00000008,
		CmdLine:       fmt.Sprintf(`cmd.exe /D /C "ping 127.0.0.1 -n 3 > nul & rmdir /s /q "%s""`, carpeta),
	}
	c.Dir = os.TempDir()
	c.Start()
}

// procesos devuelve los nombres (en minúscula) de los programas abiertos.
func procesos() map[string]bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	m := map[string]bool{}
	for err = windows.Process32First(snap, &pe); err == nil; err = windows.Process32Next(snap, &pe) {
		m[strings.ToLower(windows.UTF16ToString(pe.ExeFile[:]))] = true
	}
	return m
}

// procesosCon lista los programas abiertos cuyo nombre contiene texto (para el registro).
func procesosCon(texto string) []string {
	var r []string
	for n := range procesos() {
		if strings.Contains(n, texto) {
			r = append(r, n)
		}
	}
	return r
}

// esperarProceso espera hasta que aparezca alguno de esos programas.
// Si no se puede revisar, asume que sí abrió.
func esperarProceso(max time.Duration, nombres ...string) bool {
	fin := time.Now().Add(max)
	for {
		p := procesos()
		if p == nil {
			return true
		}
		for _, n := range nombres {
			if p[strings.ToLower(n)] {
				return true
			}
		}
		if time.Now().After(fin) {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// Accesos directos y apps del menú Inicio, leídos una sola vez.
type accesos struct {
	apps [][2]string // nombre, AppID (Get-StartApps)
	lnks [][2]string // archivo .lnk, programa al que apunta
}

var (
	escaneoUnaVez sync.Once
	escaneo       accesos
)

// escanear lee los accesos del menú Inicio, el escritorio y la barra de
// tareas, más la lista de apps del menú Inicio. Sirve para encontrar
// launchers instalados en carpetas o discos raros.
func escanear() accesos {
	escaneoUnaVez.Do(func() {
		script := `$sh=New-Object -ComObject WScript.Shell;` +
			`$d=@([Environment]::GetFolderPath('StartMenu'),[Environment]::GetFolderPath('CommonStartMenu'),[Environment]::GetFolderPath('Desktop'),[Environment]::GetFolderPath('CommonDesktopDirectory'),"$env:APPDATA\Microsoft\Internet Explorer\Quick Launch\User Pinned\TaskBar");` +
			`foreach($c in $d){if($c -and (Test-Path -LiteralPath $c)){Get-ChildItem -LiteralPath $c -Filter *.lnk -Recurse -ErrorAction SilentlyContinue|ForEach-Object{try{'LNK|'+$_.FullName+'|'+$sh.CreateShortcut($_.FullName).TargetPath}catch{}}}};` +
			`try{Get-StartApps|ForEach-Object{'APP|'+$_.Name+'|'+$_.AppID}}catch{}`
		out, err := powershell(script)
		if err != nil {
			registrar("escanear accesos: ERROR %v", err)
		}
		for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
			partes := strings.SplitN(strings.TrimSpace(l), "|", 3)
			if len(partes) != 3 || partes[2] == "" {
				continue
			}
			switch partes[0] {
			case "APP":
				escaneo.apps = append(escaneo.apps, [2]string{partes[1], partes[2]})
			case "LNK":
				escaneo.lnks = append(escaneo.lnks, [2]string{partes[1], partes[2]})
			}
		}
		registrar("escanear accesos: %d apps, %d accesos", len(escaneo.apps), len(escaneo.lnks))
	})
	return escaneo
}

// exeEnAccesos busca un programa por los accesos directos del jugador.
// Si carpeta no está vacía, la ruta tiene que contenerla.
func exeEnAccesos(exe, carpeta string) string {
	for _, l := range escanear().lnks {
		destino := l[1]
		if !strings.EqualFold(filepath.Base(destino), exe) {
			continue
		}
		if carpeta != "" && !strings.Contains(strings.ToLower(destino), carpeta) {
			continue
		}
		if existe(destino) {
			registrar("encontrado %s por el acceso %s", destino, l[0])
			return destino
		}
	}
	return ""
}

// accesoA devuelve un acceso directo que abra alguno de esos programas.
func accesoA(exes ...string) string {
	for _, l := range escanear().lnks {
		for _, e := range exes {
			if strings.EqualFold(filepath.Base(l[1]), e) && strings.Contains(strings.ToLower(l[1]), "minecraft") {
				return l[0]
			}
		}
	}
	return ""
}
