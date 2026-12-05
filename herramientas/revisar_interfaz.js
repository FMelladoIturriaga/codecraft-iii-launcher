// Revisa todas las pantallas con datos "peores casos" y busca solapes.
const { chromium } = require('playwright');
const path = require('path');
const WEB = process.argv[2];
const OUT = process.argv[3] || '/tmp/ui/shots';
const fs = require('fs'); fs.mkdirSync(OUT, { recursive: true });

const mock = (modo) => `
window.__modo = ${JSON.stringify(modo)};
const largo = "C:\\\\Users\\\\María José Ñuñez Fernández\\\\OneDrive - Colegio San Ignacio\\\\AppData\\\\Roaming\\\\CodeCraft III";
const info = {
  modo: __modo === "launcher" ? "launcher" : (__modo === "desinstalar" ? "desinstalar" : "instalar"),
  version: "0.10.12", instalador: "0.1.4",
  estado: { instalado: __modo !== "instalar", launcher: "oficial", rendimiento: true, escritorio: true, servidor: true, ram: 4096 },
  launchers: [
    { id: "prism", nombre: "Prism Launcher", encontrado: true, detalle: "Encontrado · directo al server" },
    { id: "oficial", nombre: "Launcher oficial", encontrado: true, detalle: "Encontrado" },
    { id: "modrinth", nombre: "Modrinth App", encontrado: false, detalle: "No encontrado" },
  ],
  carpeta: largo, actualizar: true, hayServer: true, ramTotal: 32768, nombreLauncher: "Launcher oficial",
};
window.go = { main: { App: {
  Inicio: async () => info,
  EstadoServer: async () => ({ enLinea: true, jugadores: 128, maximo: 200 }),
  Tamano: () => {}, Instalar: () => new Promise(() => {}), Jugar: () => new Promise(() => {}),
  Reparar: () => new Promise(() => {}), Desinstalar: async () => "En Modrinth App, borra el perfil \\"CodeCraft III\\" (clic derecho > Eliminar). Tus capturas y opciones quedaron en Documentos\\\\CodeCraft III (respaldo).",
  Salir: () => {}, AbrirCarpetaJuego: () => {}, AbrirRegistro: () => {},
}}};
const oyentes = {};
window.runtime = { EventsOn: (n, f) => { oyentes[n] = f; } };
window.__emitir = (n, d) => oyentes[n] && oyentes[n](d);
`;

// Busca elementos con contenido que se tocan sin estar uno dentro del otro,
// y textos cortados o que se salen del lienzo.
const detector = () => {
  const lienzo = document.getElementById('lienzo');
  const L = lienzo.getBoundingClientRect();
  const pant = document.querySelector('.pantalla.on');
  // Rectángulo visible: recortado por los padres con overflow oculto.
  const visible = (e) => {
    let r = e.getBoundingClientRect(); let x1 = r.left, y1 = r.top, x2 = r.right, y2 = r.bottom;
    for (let p = e.parentElement; p && p !== document.body; p = p.parentElement) {
      const o = getComputedStyle(p).overflow; if (o === 'visible') continue;
      const q = p.getBoundingClientRect(); x1 = Math.max(x1, q.left); y1 = Math.max(y1, q.top); x2 = Math.min(x2, q.right); y2 = Math.min(y2, q.bottom);
    }
    return { left: x1, top: y1, right: x2, bottom: y2, ok: x2 - x1 > 2 && y2 - y1 > 2 };
  };
  const hojas = [...pant.querySelectorAll('*')].filter((e) => {
    const r = e.getBoundingClientRect(); const cs = getComputedStyle(e);
    if (!visible(e).ok) return false;
    if (!r.width || !r.height || cs.visibility === 'hidden' || cs.opacity === '0') return false;
    if (e.classList.contains('sombra')) return false;
    const texto = [...e.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
    return texto || ['IMG', 'INPUT', 'A'].includes(e.tagName) || e.classList.contains('ck') || e.classList.contains('prog') || e.classList.contains('la');
  });
  const malos = [];
  const nombre = (e) => e.tagName.toLowerCase() + (e.id ? '#' + e.id : '') + (e.className && typeof e.className === 'string' ? '.' + e.className.split(' ').join('.') : '') + ' "' + (e.textContent || '').trim().slice(0, 30) + '"';
  for (let i = 0; i < hojas.length; i++) {
    const a = hojas[i], ra = visible(a);
    if (ra.left < L.left - 1 || ra.right > L.right + 1 || ra.top < L.top - 1 || ra.bottom > L.bottom + 1) malos.push('FUERA ' + nombre(a));
    if (a.scrollWidth > a.clientWidth + 1 && getComputedStyle(a).overflow !== 'visible' && !a.classList.contains('ruta') && !a.closest('.estado')) malos.push('CORTADO ' + nombre(a));
    for (let j = i + 1; j < hojas.length; j++) {
      const b = hojas[j];
      if (a.contains(b) || b.contains(a)) continue;
      const rb = visible(b);
      const x = Math.min(ra.right, rb.right) - Math.max(ra.left, rb.left);
      const y = Math.min(ra.bottom, rb.bottom) - Math.max(ra.top, rb.top);
      if (x > 1 && y > 1) malos.push('SOLAPE ' + nombre(a) + '  <->  ' + nombre(b));
    }
  }
  return malos;
};

(async () => {
  const b = await chromium.launch();
  const tamanos = (process.env.TAM || '880x580,640x490,1100x700,600x400').split(',').map((s) => s.split('x').map(Number));
  const casos = [
    ['instalar', 'p-instalar', null],
    ['instalar', 'p-instalar-avanzado', async (p) => { await p.click('#b-avanzado'); }],
    ['instalar', 'p-instalando', async (p) => {
      await p.click('#b-instalar');
      await p.evaluate(() => __emitir('progreso', { pct: 63, texto: 'Fabric API 0.169.0+26.3 (2 de 8) descargando desde cdn.modrinth.com', hecho: [
        'Launcher oficial con Fabric 0.20.1 para Minecraft 26.3', 'CodeCraft III 0.10.12', 'Fabric API 0.169.0+26.3', 'Sodium 0.9.4-beta.2', 'Lithium 0.26.4', 'FerriteCore 9.0.0', 'ImmediatelyFast 1.17.1', 'EntityCulling 1.12.2', 'Perfil CodeCraft III',
        'No se pudo crear el acceso directo: abre CodeCraft III desde Configuración > Aplicaciones o vuelve a abrir este instalador'] }));
    }],
    ['instalar', 'p-listo', async (p) => { await p.evaluate(() => { document.getElementById('listo-texto').innerHTML = 'Dejamos un ícono CodeCraft III en tu escritorio.<br>Modrinth App va a importar el perfil: acepta y espera que termine.<br>Este instalador se borra solo al cerrar: ya no lo necesitas.'; mostrar('p-listo'); }); }],
    ['instalar', 'p-error', async (p) => { await p.evaluate(() => falla('no pudimos abrir el launcher oficial. Ábrelo tú como siempre: el perfil CodeCraft III ya está elegido. Si no lo tienes, ve a Opciones y elige otro launcher. Detalle: Get "https://cdn.modrinth.com/data/AANobbMI/versions/abc/sodium-fabric-0.9.4-beta.2+mc26.3.jar": dial tcp: lookup cdn.modrinth.com: no such host', () => {}, 'p-instalar')); }],
    ['launcher', 'p-launcher', async (p) => { await p.waitForTimeout(200); await p.evaluate(() => { document.getElementById('nota-l').textContent = 'Fabric API 0.169.0+26.3 (2 de 8) descargando desde cdn.modrinth.com'; }); }],
    ['launcher', 'p-opciones', async (p) => { await p.waitForTimeout(200); await p.click('#b-opciones'); }],
    ['launcher', 'p-desinstalar', async (p) => { await p.waitForTimeout(200); await p.click('#b-desinstalar'); }],
    ['launcher', 'p-adios', async (p) => { await p.waitForTimeout(200); await p.click('#b-desinstalar'); await p.click('#b-des-si'); }],
    ['launcher', 'p-error-l', async (p) => { await p.waitForTimeout(200); await p.evaluate(() => falla('Prism Launcher no se abrió. Usa Reparar y vuelve a intentar', () => {}, 'p-launcher')); }],
  ];
  let total = 0;
  for (const [w, h] of tamanos) {
    for (const [modo, nombre, accion] of casos) {
      const ctx = await b.newContext({ viewport: { width: w, height: h }, deviceScaleFactor: +(process.env.DPR || 1) });
      const p = await ctx.newPage();
      await p.addInitScript(mock(modo));
      await p.goto('file://' + path.join(WEB, 'index.html'));
      await p.waitForTimeout(300);
      if (accion) await accion(p);
      await p.waitForTimeout(500);
      const malos = await p.evaluate(detector);
      total += malos.length;
      console.log(`${w}x${h} ${nombre}: ${malos.length ? '\n   ' + [...new Set(malos)].join('\n   ') : 'ok'}`);
      await p.screenshot({ path: `${OUT}/${w}x${h}_${nombre}.png` });
      await ctx.close();
    }
  }
  await b.close();
  console.log('TOTAL', total);
})();
