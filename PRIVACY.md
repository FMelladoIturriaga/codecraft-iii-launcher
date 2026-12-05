# Privacy policy / Política de privacidad

**CodeCraft III installer and launcher do not collect, store or send any personal data.** There are no accounts, analytics, telemetry or ads.

## Network connections (and why)

| Connection | Why | When |
| --- | --- | --- |
| `fmelladoiturriaga.github.io` | Reads the list of files to install (`manifiesto.json`) and checks for new versions | Each time the window opens |
| `github.com` / `objects.githubusercontent.com` | Downloads the CodeCraft III mod, new launcher versions and (if needed) Prism Launcher | Install, repair and update |
| `api.github.com` | Finds the latest Prism Launcher release | Only when Prism Launcher is installed by this program |
| `cdn.modrinth.com` | Downloads Fabric API and the performance mods from their official source | Install, repair and update |
| `meta.fabricmc.net` | Downloads the Fabric loader profile for the official launcher | Install with the official Minecraft launcher |
| The CodeCraft III server address | Shows if the server is online and how many players are connected (Minecraft server list ping) | When the launcher window opens |

These requests only send what any web browser sends (IP address and a User-Agent with the program name and version). Every downloaded file is checked against a SHA-512 or SHA-1 hash before it is used.

## What it changes on your PC

Everything is listed in the installer and removed by **Uninstall** (also available in Windows Settings > Apps):

- `%APPDATA%\CodeCraft III` (launcher, settings, game folder, diagnostic log `registro.txt` that never leaves your PC).
- A "CodeCraft III" profile or instance in the launcher you choose (official launcher, Prism Launcher or Modrinth App). Your other profiles, worlds and mods are not touched.
- Desktop and Start menu shortcuts, and an entry in Settings > Apps.

## Turning off network access

Updates can be avoided by not opening the launcher; the game itself (with the CodeCraft III mod) can check for mod updates and this can be turned off with `"revisarActualizaciones": false` in `config/codecraft.json` inside the game folder.

---

**Resumen:** el instalador y el launcher no recogen ni envían datos personales. Solo se conectan para bajar los archivos del juego desde sus fuentes oficiales y ver si el server está en línea. Todo lo que instala se borra con Desinstalar.
