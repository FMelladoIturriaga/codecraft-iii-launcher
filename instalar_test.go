package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Prueba la instalación completa en carpetas temporales (sin abrir nada real).
func prepararEntorno(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	return dir
}

func TestServersDat(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "servers.dat")
	// Un servers.dat con un server del jugador
	raiz := nuevoCompuesto()
	s := nuevoCompuesto()
	s.Poner("name", 8, "Mi server")
	s.Poner("ip", 8, "mio.net")
	raiz.Poner("servers", 9, &nbtLista{Tipo: 10, Items: []any{s}})
	var b bytes.Buffer
	escribirNBT(&b, raiz)
	os.WriteFile(ruta, b.Bytes(), 0o644)

	if err := agregarServidor(ruta, "CodeCraft III", "play.ejemplo.cl"); err != nil {
		t.Fatal(err)
	}
	if err := agregarServidor(ruta, "CodeCraft III", "play.ejemplo.cl"); err != nil {
		t.Fatal(err)
	}
	datos, _ := os.ReadFile(ruta)
	c, err := leerNBT(bytes.NewReader(datos))
	if err != nil {
		t.Fatal(err)
	}
	l := c.Valores["servers"].Valor.(*nbtLista)
	if len(l.Items) != 2 {
		t.Fatalf("esperaba 2 servers, hay %d", len(l.Items))
	}
	if l.Items[0].(*nbtCompuesto).Valores["ip"].Valor != "play.ejemplo.cl" {
		t.Fatal("el server de CodeCraft no quedó primero")
	}
}

func TestInstalarOficial(t *testing.T) {
	dir := prepararEntorno(t)
	t.Setenv("CODECRAFT_OFICIAL", "1")
	mc := filepath.Join(dir, ".minecraft")
	os.MkdirAll(mc, 0o755)
	os.WriteFile(filepath.Join(mc, "launcher_profiles.json"), []byte(`{"profiles":{"otro":{"name":"Vanilla","type":"latest-release"}},"version":3}`), 0o644)

	a := &App{man: cargarManifiestoInterno()}
	a.man.Servidor.Direccion = "play.ejemplo.cl"
	if err := a.Instalar(Opciones{Launcher: "oficial", Rendimiento: true, Escritorio: true, Servidor: true, RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	e := leerEstado()
	if !e.Instalado || e.Launcher != "oficial" {
		t.Fatalf("estado mal: %+v", e)
	}
	for _, m := range modsDeseados(a.man, e) {
		if !archivoBueno(filepath.Join(e.CarpetaJuego, "mods", m.Archivo), m) {
			t.Errorf("falta o está mal %s", m.Archivo)
		}
	}
	var raiz map[string]any
	b, _ := os.ReadFile(filepath.Join(mc, "launcher_profiles.json"))
	json.Unmarshal(b, &raiz)
	perfiles := raiz["profiles"].(map[string]any)
	if perfiles["otro"] == nil || perfiles[idPerfilOficial] == nil {
		t.Fatalf("perfiles mal: %v", perfiles)
	}
	if !existe(filepath.Join(mc, "versions", "fabric-loader-0.20.1-26.3", "fabric-loader-0.20.1-26.3.json")) {
		t.Fatal("falta la versión de Fabric")
	}
	if b, _ := os.ReadFile(filepath.Join(e.CarpetaJuego, "config", "codecraft.json")); !bytes.Contains(b, []byte(RepoReleases)) {
		t.Fatal("config del mod sin repositorio de releases")
	}
	if !existe(filepath.Join(e.CarpetaJuego, "servers.dat")) || !existe(rutaInstalada()) {
		t.Fatal("falta servers.dat o la copia del launcher")
	}

	// Sin mods de rendimiento: se borran los que puso el instalador, no los del jugador.
	os.WriteFile(filepath.Join(e.CarpetaJuego, "mods", "mio.jar"), []byte("x"), 0o644)
	if err := a.Instalar(Opciones{Launcher: "oficial", Rendimiento: false, Escritorio: true, Servidor: true, RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	if existe(filepath.Join(e.CarpetaJuego, "mods", a.man.Rendimiento[0].Archivo)) {
		t.Fatal("Sodium debía borrarse")
	}
	if !existe(filepath.Join(e.CarpetaJuego, "mods", "mio.jar")) {
		t.Fatal("se borró un mod del jugador")
	}

	// Desinstalar
	if _, err := a.Desinstalar(true); err != nil {
		t.Fatal(err)
	}
	a.shutdown(nil)
	b, _ = os.ReadFile(filepath.Join(mc, "launcher_profiles.json"))
	raiz = nil
	json.Unmarshal(b, &raiz)
	if raiz["profiles"].(map[string]any)[idPerfilOficial] != nil {
		t.Fatal("el perfil sigue")
	}
	if existe(carpetaBase()) {
		t.Fatal("la carpeta sigue")
	}
	if existe(filepath.Join(mc, "versions", "fabric-loader-0.20.1-26.3")) {
		t.Fatal("la versión de Fabric sigue")
	}
	if !existe(filepath.Join(carpetaDocumentos(), "CodeCraft III (respaldo)", "options.txt")) {
		t.Fatal("no se guardaron las opciones")
	}
}

func TestInstalarPrismExistente(t *testing.T) {
	dir := prepararEntorno(t)
	datos := filepath.Join(dir, "PrismLauncher")
	os.MkdirAll(datos, 0o755)
	exe := filepath.Join(dir, "prismlauncher.exe")
	os.WriteFile(exe, nil, 0o755)
	t.Setenv("CODECRAFT_PRISM", exe)
	os.WriteFile(filepath.Join(datos, "prismlauncher.cfg"), []byte("[General]\nInstanceDir=mis-instancias\n"), 0o644)

	a := &App{man: cargarManifiestoInterno()}
	if err := a.Instalar(Opciones{Launcher: "prism", Rendimiento: true, Escritorio: true, Servidor: true, RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	inst := filepath.Join(datos, "mis-instancias", idInstanciaPrism)
	for _, f := range []string{"instance.cfg", "mmc-pack.json", "minecraft/mods/" + a.man.Mods[0].Archivo} {
		if !existe(filepath.Join(inst, f)) {
			t.Fatalf("falta %s", f)
		}
	}
	if err := a.Jugar(); err != nil {
		t.Fatal(err)
	}
}

func TestMrpack(t *testing.T) {
	prepararEntorno(t)
	m := cargarManifiestoInterno()
	m.Servidor.Direccion = "play.ejemplo.cl"
	if err := crearMrpack(m, Estado{Rendimiento: true, Servidor: true}); err != nil {
		t.Fatal(err)
	}
	if !existe(rutaMrpack()) {
		t.Fatal("no se creó el .mrpack")
	}
}

func TestVersiones(t *testing.T) {
	if compararVersiones("0.1.10", "0.1.9") != 1 || compararVersiones("0.2", "0.2.0") != 0 || compararVersiones("0.1.0", "0.2.0") != -1 {
		t.Fatal("comparación de versiones mal")
	}
}

// Launcher oficial que nunca se abrió (sin launcher_profiles.json) y el de
// la tienda con su propio archivo: los dos deben quedar con el perfil.
func TestOficialSinPerfilesYTienda(t *testing.T) {
	dir := prepararEntorno(t)
	t.Setenv("CODECRAFT_OFICIAL", "1")
	mc := filepath.Join(dir, ".minecraft")
	a := &App{man: cargarManifiestoInterno()}
	if err := a.Instalar(Opciones{Launcher: "oficial", RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	o := &oficial{}
	if !o.Listo(a.man, leerEstado()) {
		t.Fatal("recién instalado debería estar listo")
	}
	// Ahora aparece el archivo de la tienda (vacío de nuestro perfil).
	os.WriteFile(filepath.Join(mc, "launcher_profiles_microsoft_store.json"), []byte(`{"profiles":{}}`), 0o644)
	if o.Listo(a.man, leerEstado()) {
		t.Fatal("sin perfil en el archivo de la tienda no debería estar listo")
	}
	if err := a.Jugar(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"launcher_profiles.json", "launcher_profiles_microsoft_store.json"} {
		b, _ := os.ReadFile(filepath.Join(mc, n))
		var raiz map[string]map[string]any
		json.Unmarshal(b, &raiz)
		if raiz["profiles"][idPerfilOficial] == nil {
			t.Errorf("%s sin perfil", n)
		}
	}
	// Desinstalar lo saca de los dos.
	if _, err := o.Quitar(leerEstado()); err != nil {
		t.Fatal(err)
	}
	if existe(filepath.Join(mc, "versions", idVersionFabric(a.man))) {
		t.Error("quedó la versión de Fabric")
	}
}

// Perfil de Modrinth renombrado por la app ("CodeCraft III (1)").
func TestModrinthRenombrado(t *testing.T) {
	prepararEntorno(t)
	p := filepath.Join(carpetaModrinth(), "profiles", "CodeCraft III (1)")
	os.MkdirAll(filepath.Join(p, "config"), 0o755)
	os.WriteFile(filepath.Join(p, "config", "codecraft.json"), []byte(`{}`), 0o644)
	os.MkdirAll(filepath.Join(carpetaModrinth(), "profiles", "Otro"), 0o755)
	if perfilModrinth() != p {
		t.Fatalf("encontró %s", perfilModrinth())
	}
}

// Instancia de Prism borrada a mano: Jugar la vuelve a crear.
func TestPrismInstanciaBorrada(t *testing.T) {
	dir := prepararEntorno(t)
	exe := filepath.Join(dir, "Prism", "prismlauncher.exe")
	os.MkdirAll(filepath.Dir(exe), 0o755)
	os.WriteFile(exe, nil, 0o755)
	os.WriteFile(filepath.Join(dir, "Prism", "portable.txt"), nil, 0o644)
	t.Setenv("CODECRAFT_PRISM", exe)
	a := &App{man: cargarManifiestoInterno()}
	if err := a.Instalar(Opciones{Launcher: "prism", RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	inst := filepath.Join(dir, "Prism", "instances", idInstanciaPrism)
	os.RemoveAll(inst)
	if err := a.Jugar(); err != nil {
		t.Fatal(err)
	}
	if !existe(filepath.Join(inst, "instance.cfg")) {
		t.Fatal("Jugar no volvió a crear la instancia")
	}
}

// El launcher borra el setup solo si es el mismo archivo que se anotó.
func TestQuitarSetup(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "CodeCraft-III-setup.exe")
	os.WriteFile(ruta, []byte("setup"), 0o755)
	info, _ := os.Stat(ruta)
	s := SetupDescargado{Ruta: ruta, Tamano: info.Size(), Fecha: info.ModTime().Unix()}
	if quitarSetup(s, ruta) {
		t.Fatal("no debe borrarse a sí mismo")
	}
	otro := s
	otro.Tamano++
	if quitarSetup(otro, "launcher.exe") || !existe(ruta) {
		t.Fatal("borró un archivo distinto")
	}
	if !quitarSetup(s, "launcher.exe") || existe(ruta) {
		t.Fatal("no borró el setup")
	}
}

// En la versión de la Store no se copia el .exe, no se registra un
// desinstalador propio y el acceso del escritorio abre la app por su id.
func TestInstalarTienda(t *testing.T) {
	dir := prepararEntorno(t)
	t.Setenv("CODECRAFT_TIENDA", "1")
	t.Setenv("CODECRAFT_OFICIAL", "1")
	os.MkdirAll(filepath.Join(dir, ".minecraft"), 0o755)
	a := &App{man: cargarManifiestoInterno()}
	if err := a.Instalar(Opciones{Launcher: "oficial", Escritorio: true, RAM: 4096}); err != nil {
		t.Fatal(err)
	}
	e := leerEstado()
	if !e.Instalado || e.Setup != nil {
		t.Fatalf("estado mal: %+v", e)
	}
	if existe(rutaInstalada()) {
		t.Fatal("la versión de la Store no debe copiarse")
	}
	if !existe(filepath.Join(carpetaEscritorio(), "CodeCraft III.lnk")) {
		t.Fatal("falta el acceso del escritorio")
	}
	if !corriendoInstalado() {
		t.Fatal("la versión de la Store siempre es el launcher instalado")
	}
	// Sin Prism instalado no se baja: se pide instalarlo desde su página.
	t.Setenv("CODECRAFT_PRISM", "")
	if err := a.Instalar(Opciones{Launcher: "prism", Escritorio: true, RAM: 4096}); err == nil {
		t.Fatal("en la Store no se debe bajar Prism")
	}
}
