# Esmeralda pixel original (corte esmeralda octogonal), 16x16, y los íconos.
from PIL import Image, ImageFilter
C = {'o': (15, 46, 23, 255), 'd': (31, 122, 48, 255), 'k': (24, 92, 37, 255), 'm': (47, 191, 74, 255),
     'l': (125, 255, 106, 255), 'w': (220, 255, 210, 255), 'n': (88, 224, 92, 255), '.': (0, 0, 0, 0)}
G = [
    "................",
    "................",
    ".....oooooo.....",
    "....ollllllo....",
    "...ollwlllllo...",
    "...olwnnnnnko...",
    "...olwmmmmmko...",
    "...olnmmmmmko...",
    "...olmmmmmmko...",
    "...olmmmmmmdo...",
    "...onmmmmmmdo...",
    "...onmmmmmkdo...",
    "...onkkkkkkdo...",
    "....oddddddo....",
    ".....oooooo.....",
    "................",
]
assert all(len(r) == 16 for r in G)
gema = Image.new('RGBA', (16, 16))
for y, r in enumerate(G):
    for x, c in enumerate(r):
        gema.putpixel((x, y), C[c])
gema.save('gema16.png')

def comp(N, items, blur):
    out = Image.new('RGBA', (N, N), (0, 0, 0, 0)); m = Image.new('L', (N, N), 0)
    ims = [(x, y, gema.resize((16 * s, 16 * s), Image.NEAREST)) for x, y, s in items]
    for x, y, im in ims: m.paste(im.split()[3], (x, y), im.split()[3])
    if blur:
        g = m.filter(ImageFilter.MaxFilter(5)).filter(ImageFilter.GaussianBlur(blur)).point(lambda v: min(255, int(v * .55)))
        gl = Image.new('RGBA', (N, N), (125, 255, 106, 0)); gl.putalpha(g); out.alpha_composite(gl)
    for x, y, im in ims:
        l = Image.new('RGBA', (N, N), (0, 0, 0, 0)); l.paste(im, (x, y)); out.alpha_composite(l)
    return out

# Tres esmeraldas (III) en triángulo, como el logo.
s1, s2 = 11, 15; w1, w2 = 176, 240
cy = 256; big_y = cy - w2 // 2 - 30; small_y = cy - w1 // 2 + 30 + 15
top = big_y; bot = small_y + w1; dy = (512 - (bot - top)) // 2 - top
tres = comp(512, [(256 - 138 - w1 // 2, small_y + dy, s1), (256 + 138 - w1 // 2, small_y + dy, s1), (256 - w2 // 2, big_y + dy, s2)], 20)
tres.save('esmeraldas.png')

# Ícono: en tamaños chicos una sola gema nítida; en grandes, las tres.
def icono(n):
    if n <= 32:
        s = n // 16
        im = Image.new('RGBA', (n, n)); im.alpha_composite(gema.resize((16 * s, 16 * s), Image.NEAREST), ((n - 16 * s) // 2, (n - 16 * s) // 2))
        return im
    t3 = comp(512, [(40, 512 - 192 - 48, 12), (512 - 40 - 192, 512 - 192 - 48, 12), (256 - 136, 30, 17)], 22)
    return t3.resize((n, n), Image.LANCZOS if n < 256 else Image.NEAREST)
icono(64).save('icono.png')
grande = icono(256)
grande.save('icono.ico', sizes=[(16, 16), (24, 24), (32, 32), (48, 48), (64, 64), (128, 128), (256, 256)],
            append_images=[icono(n) for n in (16, 24, 32, 48, 64, 128)])
vista = Image.new('RGBA', (512 + 16 * 20 + 64 + 60, 512), (5, 5, 5, 255))
vista.alpha_composite(tres, (0, 0)); vista.alpha_composite(gema.resize((320, 320), Image.NEAREST), (532, 96)); vista.alpha_composite(icono(64), (872, 224))
vista.convert('RGB').save('vista.png')
