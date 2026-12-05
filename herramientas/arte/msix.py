# Íconos del paquete MSIX (Microsoft Store) a partir de la esmeralda original.
# Uso: python3 herramientas/arte/msix.py  -> deja los PNG en msix/Assets/
import os, runpy, tempfile
from PIL import Image

aqui = os.path.dirname(os.path.abspath(__file__))
salida = os.path.join(aqui, '..', '..', 'msix', 'Assets')
os.makedirs(salida, exist_ok=True)
with tempfile.TemporaryDirectory() as t:
    os.chdir(t)  # gema.py deja sus PNG de muestra en la carpeta actual
    ns = runpy.run_path(os.path.join(aqui, 'gema.py'))
gema, comp = ns['gema'], ns['comp']

def una(n, margen=0.0):
    """Una gema pixel nítida (escala entera) centrada en n x n."""
    s = max(1, int(n * (1 - margen)) // 16)
    im = Image.new('RGBA', (n, n))
    g = gema.resize((16 * s, 16 * s), Image.NEAREST)
    im.alpha_composite(g, ((n - g.width) // 2, (n - g.height) // 2))
    return im

def tres(alto):
    """Las tres gemas (III) en alto x alto, con escala pixel entera."""
    t3 = comp(512, [(40, 512 - 192 - 48, 12), (512 - 40 - 192, 512 - 192 - 48, 12), (256 - 136, 30, 17)], 22)
    return t3.resize((alto, alto), Image.LANCZOS)

def lienzo(w, h, im):
    c = Image.new('RGBA', (w, h))
    c.alpha_composite(im, ((w - im.width) // 2, (h - im.height) // 2))
    return c

def guardar(nombre, im):
    im.save(os.path.join(salida, nombre))

for esc, f in ((100, 1), (200, 2)):
    guardar(f'Square44x44Logo.scale-{esc}.png', una(44 * f, 0.15))
    guardar(f'StoreLogo.scale-{esc}.png', una(50 * f, 0.1))
    guardar(f'Square150x150Logo.scale-{esc}.png', lienzo(150 * f, 150 * f, tres(100 * f)))
    guardar(f'Wide310x150Logo.scale-{esc}.png', lienzo(310 * f, 150 * f, tres(100 * f)))
for n in (16, 24, 32, 48, 256):
    im = una(n) if n <= 48 else tres(n)
    guardar(f'Square44x44Logo.targetsize-{n}.png', im)
    guardar(f'Square44x44Logo.targetsize-{n}_altform-unplated.png', im)
    guardar(f'Square44x44Logo.targetsize-{n}_altform-lightunplated.png', im)
print('listo:', sorted(os.listdir(salida)))
