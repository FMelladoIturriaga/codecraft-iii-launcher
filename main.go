package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

// VersionInstalador se cambia al publicar (también con -ldflags "-X main.VersionInstalador=...").
var VersionInstalador = "0.3.0"

//go:embed all:web
var web embed.FS

//go:embed web/img/icono.png
var iconoPNG []byte

//go:embed recursos/icono.ico
var iconoICO []byte

func main() {
	app := &App{}
	for _, a := range os.Args[1:] {
		switch a {
		case "--desinstalar":
			app.desinstalar = true
		case "--jugar":
			app.jugarAlAbrir = true
		case "--diagnostico":
			// Sin ventana: deja en registro.txt cómo se ve el sistema (lo usa el CI
			// para probar el paquete de la Store) y termina.
			registrarInicio()
			return
		case "--borrar-setup":
			// Sin ventana: solo borra el setup que acaba de instalar y termina.
			borrarSetup()
			return
		}
	}
	ancho, alto := 896, 599
	// El setup y el launcher instalado usan candados distintos: si el
	// launcher está abierto, el setup igual tiene que poder abrirse.
	candado := "codecraft-iii-setup"
	if corriendoInstalado() {
		candado = "codecraft-iii-launcher"
		// La versión de la Store abre primero como instalador.
		if !tienda() || leerEstado().Instalado {
			ancho, alto = 656, 519
		}
	}
	err := wails.Run(&options.App{
		Title:            "CodeCraft III",
		Width:            ancho,
		Height:           alto,
		DisableResize:    true,
		BackgroundColour: &options.RGBA{R: 5, G: 5, B: 5, A: 255},
		AssetServer:      &assetserver.Options{Assets: web},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Bind:             []interface{}{app},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: candado,
		},
		Windows: &windows.Options{
			Theme: windows.Dark,
			// Windows 10 viejos pueden no tener WebView2 (lo que dibuja la ventana):
			// Wails ofrece instalarlo, con estos textos en español.
			Messages: &windows.Messages{
				InstallationRequired: "CodeCraft III necesita un componente de Windows llamado WebView2. Presiona Aceptar para instalarlo (se baja solo, espera un momento).",
				UpdateRequired:       "CodeCraft III necesita actualizar WebView2, un componente de Windows. Presiona Aceptar para actualizarlo (se baja solo, espera un momento).",
				MissingRequirements:  "Falta un componente",
				Webview2NotInstalled: "WebView2 no está instalado",
				Error:                "Error",
				FailedToInstall:      "No se pudo instalar WebView2. Revisa tu internet y vuelve a abrir CodeCraft III.",
				DownloadPage:         "CodeCraft III necesita WebView2. Presiona Aceptar para abrir la página de descarga. Versión mínima: ",
				PressOKToInstall:     "Presiona Aceptar para instalar.",
				ContactAdmin:         "CodeCraft III necesita WebView2 y este PC no deja instalarlo. Pídele al administrador del equipo que lo instale.",
				InvalidFixedWebview2: "La versión de WebView2 indicada no sirve.",
				WebView2ProcessCrash: "WebView2 se cerró de golpe. Vuelve a abrir CodeCraft III.",
			},
		},
	})
	if err != nil {
		println(err.Error())
	}
}
