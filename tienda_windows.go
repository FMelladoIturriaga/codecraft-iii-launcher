//go:build windows

package main

import (
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procPaquete       = kernel32.NewProc("GetCurrentPackageFullName")
	procFamilia       = kernel32.NewProc("GetCurrentPackageFamilyName")
	tiendaUnaVez      sync.Once
	esTienda          bool
	familiaDelPaquete string
)

// tienda dice si corremos como paquete MSIX (versión de la Microsoft Store).
// En ese caso Windows instala, actualiza y desinstala el programa.
func tienda() bool {
	tiendaUnaVez.Do(func() {
		if procPaquete.Find() != nil {
			return // Windows sin paquetes (no debería pasar en 10/11)
		}
		var n uint32
		r, _, _ := procPaquete.Call(uintptr(unsafe.Pointer(&n)), 0)
		// 15700 = APPMODEL_ERROR_NO_PACKAGE; 122 = ERROR_INSUFFICIENT_BUFFER (sí hay paquete)
		esTienda = r == 122 || (r == 0 && n > 0)
		if !esTienda {
			return
		}
		n = 0
		procFamilia.Call(uintptr(unsafe.Pointer(&n)), 0)
		if n > 0 {
			buf := make([]uint16, n)
			if r, _, _ := procFamilia.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
				familiaDelPaquete = windows.UTF16ToString(buf)
			}
		}
	})
	return esTienda
}

// crearAccesoTienda deja en el escritorio un acceso que abre la app de la
// Store por su id (el .exe del paquete no se puede abrir directo).
func crearAccesoTienda(lnk string) error {
	tienda()
	explorer := filepath.Join(os.Getenv("WINDIR"), "explorer.exe")
	icono := filepath.Join(carpetaBase(), "icono.ico")
	escribirSeguro(icono, iconoICO)
	destino := `shell:AppsFolder\` + familiaDelPaquete + `!App`
	s := "$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + psTexto(lnk) + ");$s.TargetPath=" + psTexto(explorer) +
		";$s.Arguments=" + psTexto(destino) + ";$s.IconLocation=" + psTexto(icono+",0") + ";$s.Description='Jugar CodeCraft III';$s.Save()"
	out, err := powershell(s)
	if err != nil || !existe(lnk) {
		registrar("acceso de la Store: ERROR %v %s", err, out)
		return err
	}
	return nil
}

// lanzarFuera abre un programa fuera del paquete de la Store, para que
// Prism, Modrinth App o Java no queden "dentro" de CodeCraft III
// (si no, Windows los cerraría al actualizar la app).
func lanzarFuera(exe string, args ...string) (int, error) {
	lista, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return 0, err
	}
	defer lista.Delete()
	// PROC_THREAD_ATTRIBUTE_DESKTOP_APP_POLICY con
	// PROCESS_CREATION_DESKTOP_APP_BREAKAWAY_OVERRIDE | ..._ENABLE_PROCESS_TREE
	politica := uint32(0x04 | 0x01)
	if err := lista.Update(0x00020012, unsafe.Pointer(&politica), unsafe.Sizeof(politica)); err != nil {
		return 0, err
	}
	si := &windows.StartupInfoEx{ProcThreadAttributeList: lista.List()}
	si.Cb = uint32(unsafe.Sizeof(*si))
	linea, err := syscall.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{exe}, args...)))
	if err != nil {
		return 0, err
	}
	dir, _ := syscall.UTF16PtrFromString(filepath.Dir(exe))
	var pi windows.ProcessInformation
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | 0x00000008 | 0x00000200) // DETACHED_PROCESS | NEW_PROCESS_GROUP
	if err := windows.CreateProcess(nil, linea, nil, nil, false, flags, nil, dir, &si.StartupInfo, &pi); err != nil {
		return 0, err
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return int(pi.ProcessId), nil
}
