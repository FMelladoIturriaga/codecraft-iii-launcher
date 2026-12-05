# Instalador y mini launcher de CodeCraft III

Un solo programa para Windows (Go + Wails, sin Java):

- **Instalador:** elige launcher (Prism, oficial o Modrinth App), instala Fabric, el mod CodeCraft III, Fabric API y los mods de rendimiento, agrega el server a la lista y deja el ícono en el escritorio.
- **Mini launcher:** el ícono del escritorio abre una ventana con **Jugar**, **Reparar**, **Opciones** y **Desinstalar**. También aparece en Configuración > Aplicaciones para desinstalarlo como cualquier programa.

## Cómo funciona

| Launcher | Qué hace |
| --- | --- |
| Prism (recomendado) | Crea la instancia `codecraft-iii` y la abre con `--launch` y `--server`, así entra directo al server. Si no tienes Prism, baja la versión portable oficial a `%APPDATA%\CodeCraft III\Prism`. |
| Oficial | Instala la versión `fabric-loader-0.20.1-26.3` (igual que el instalador de Fabric) y un perfil "CodeCraft III" con carpeta propia en `%APPDATA%\CodeCraft III\juego`. |
| Modrinth App | Arma un `.mrpack` y lo abre para que Modrinth App lo importe. Después actualiza los mods directo en su carpeta. |

- Todo lo que se instala está en `recursos/manifiesto.json` (una copia va dentro del .exe). Al abrirse, el programa baja el manifiesto al día de la página (`descargas/manifiesto.json`) y, si la versión es más nueva, **Jugar** actualiza antes de abrir.
- Cada mod se baja de su fuente oficial y se verifica su SHA-512: los de rendimiento y Fabric API desde Modrinth, y el mod CodeCraft III desde los releases de [codecraft-iii-web](https://github.com/FMelladoIturriaga/codecraft-iii-web/releases). El .exe no lleva ningún mod adentro.
- Los mods que el jugador agrega a mano no se borran nunca: solo se quitan los que puso el instalador.
- Estado guardado en `%APPDATA%\CodeCraft III\estado.json`.

## Compilar

Requiere Go 1.24 o más nuevo. No hace falta la CLI de Wails ni npm (la ventana es HTML simple en `web/`).

```
cd codecraft-iii-launcher
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -tags desktop,production -ldflags "-H windowsgui -s -w" -o CodeCraft-III-setup.exe .
```

En Windows (PowerShell): `$env:CGO_ENABLED=0; go build -trimpath -tags desktop,production -ldflags "-H windowsgui -s -w" -o CodeCraft-III-setup.exe .`

Ícono y datos de versión del .exe: antes de compilar, `cd winres && llvm-windres --target=pe-x86-64 -i recurso.rc -o ../rsrc_windows_amd64.syso` (cambia la versión en `recurso.rc` al publicar).

## Publicar una versión nueva (cómo llegan las actualizaciones)

- **Launcher (este repo):** sube `VersionInstalador` en `main.go` y la versión en `winres/recurso.rc`, y publica un release con tag nuevo `vX.Y.Z` desde Releases > Draft a new release (sin adjuntar nada). GitHub Actions (`.github/workflows/compilar.yml`) prueba, compila, firma con SignPath (cuando esté activo) y le sube `CodeCraft-III-setup.exe` y `SHA256.txt` a ese release en unos 2 minutos. La página siempre baja el .exe de `releases/latest`.
- **Mod:** sus releases siguen en [codecraft-iii-web](https://github.com/FMelladoIturriaga/codecraft-iii-web) (tag = versión del mod). El mod los revisa al abrir el juego.
- **Manifiesto:** `sitio/descargas/manifiesto.json` en `codecraft-iii-web` (GitHub Pages) lo lee el mini launcher cada vez que se abre. Si su `version` es mayor que la instalada, **Jugar** actualiza antes de abrir; si trae `instalador` con versión mayor, el launcher se reemplaza solo. Se genera con `python herramientas/generar_manifiesto.py --version X.Y.Z --mod codecraft-X.Y.Z.jar --instalador CodeCraft-III-setup.exe`.

## Probar sin Windows

En Linux los tests instalan todo en carpetas temporales (con `XDG_CONFIG_HOME`) y no abren nada real: ver `instalar_test.go`.

## Licencia, firma y privacidad

- Código bajo licencia [MIT](LICENSE). La fuente [Monocraft](https://github.com/IdreesInc/Monocraft) va bajo SIL OFL 1.1 (`web/fuentes/OFL-Monocraft.txt`). La esmeralda pixel es original (`herramientas/arte/gema.py`). Este repositorio no incluye nada de Minecraft ni de Mojang.
- Los nombres y logos de CodeCraft III y Asterx Studios identifican al proyecto; la licencia MIT no da permiso para usarlos como marca en otros proyectos.
- [Política de firma de código](CODE_SIGNING.md) · [Privacidad](PRIVACY.md)
