"""Genera recursos/manifiesto.json con las versiones al día desde Modrinth.

Uso:  python herramientas/generar_manifiesto.py [--version 0.1.0]

Cada mod se baja desde su fuente oficial (cdn.modrinth.com) y el instalador
verifica su SHA-512, así que no redistribuimos nada.
"""
import argparse, hashlib, json, os, sys, urllib.parse, urllib.request

AQUI = os.path.dirname(os.path.abspath(__file__))
RAIZ = os.path.dirname(AQUI)
MC = "26.3"
FABRIC = "0.20.1"
REPO = "FMelladoIturriaga/codecraft-iii-web"
PAGINA = "https://fmelladoiturriaga.github.io/codecraft-iii-web/"

OBLIGATORIOS = [("fabric-api", "Fabric API")]
RENDIMIENTO = [
    ("sodium", "Sodium"),
    ("lithium", "Lithium"),
    ("ferrite-core", "FerriteCore"),
    ("immediatelyfast", "ImmediatelyFast"),
    ("entityculling", "EntityCulling"),
]


def api(ruta):
    req = urllib.request.Request("https://api.modrinth.com/v2/" + ruta,
                                 headers={"User-Agent": "asterx/codecraft-iii-instalador"})
    with urllib.request.urlopen(req, timeout=30) as r:
        return json.load(r)


def ultimo(slug, nombre):
    q = urllib.parse.urlencode({"game_versions": json.dumps([MC]), "loaders": json.dumps(["fabric"])})
    versiones = api(f"project/{slug}/version?{q}")
    if not versiones:
        sys.exit(f"{nombre} no tiene versión para {MC}")
    # preferir release; si no hay, la beta más nueva
    v = next((x for x in versiones if x["version_type"] == "release"), versiones[0])
    f = next((x for x in v["files"] if x["primary"]), v["files"][0])
    return {"id": slug, "nombre": nombre, "archivo": f["filename"], "version": v["version_number"],
            "url": f["url"], "sha1": f["hashes"]["sha1"], "sha512": f["hashes"]["sha512"], "tamano": f["size"]}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--version", default="0.1.0")
    ap.add_argument("--servidor", default="")
    ap.add_argument("--discord", default="")
    ap.add_argument("--tag", default="", help="tag del release donde va el .exe (por defecto vVERSION; si solo cambió el launcher: vVERSION-launcher.N)")
    ap.add_argument("--version-launcher", default="", help="versión del launcher (VersionInstalador), si es distinta")
    ap.add_argument("--instalador", default="", help="ruta al .exe ya compilado de esta versión (para la autoactualización)")
    ap.add_argument("--mod", required=True, help="ruta al .jar del mod (codecraft-X.Y.Z.jar), el mismo que se sube al release")
    ap.add_argument("--tag-mod", default="", help="tag del release donde está el .jar del mod (por defecto vX.Y.Z del jar)")
    args = ap.parse_args()

    # El mod NO va dentro del instalador: se baja del release del mod en
    # GitHub (github.com está permitido en los .mrpack de Modrinth).
    jar = args.mod
    datos = open(jar, "rb").read()
    version_mod = os.path.basename(jar)[len("codecraft-"):-len(".jar")]
    tag_mod = args.tag_mod or "v" + version_mod
    mod = {"id": "codecraft", "nombre": "Mod CodeCraft III", "archivo": os.path.basename(jar),
           "version": version_mod,
           "url": f"https://github.com/{REPO}/releases/download/{tag_mod}/{os.path.basename(jar)}",
           "sha1": hashlib.sha1(datos).hexdigest(), "sha512": hashlib.sha512(datos).hexdigest(),
           "tamano": len(datos)}

    man = {
        "version": args.version,
        "minecraft": MC,
        "fabric": FABRIC,
        "servidor": {"nombre": "CodeCraft III", "direccion": args.servidor},
        "mods": [mod] + [ultimo(s, n) for s, n in OBLIGATORIOS],
        "rendimiento": [ultimo(s, n) for s, n in RENDIMIENTO],
        "pagina": PAGINA,
        "discord": args.discord,
    }
    if args.instalador:
        exe = open(args.instalador, "rb").read()
        man["instalador"] = {"id": "instalador", "nombre": "Launcher CodeCraft III", "archivo": "CodeCraft III.exe",
                             "version": args.version_launcher or args.version,
                             "url": f"https://github.com/{REPO}/releases/download/{args.tag or 'v' + args.version}/CodeCraft-III-setup.exe",
                             "sha1": hashlib.sha1(exe).hexdigest(), "sha512": hashlib.sha512(exe).hexdigest(),
                             "sha256": hashlib.sha256(exe).hexdigest(), "tamano": len(exe)}
    salida = os.path.join(RAIZ, "recursos", "manifiesto.json")
    with open(salida, "w", encoding="utf-8") as f:
        json.dump(man, f, ensure_ascii=False, indent=2)
    for m in man["mods"] + man["rendimiento"]:
        print(f"  {m['nombre']:<18} {m['version']}")
    print("Listo:", salida)


if __name__ == "__main__":
    main()
