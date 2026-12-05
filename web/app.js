// Ventana del instalador y mini launcher de CodeCraft III.
// Llama a Go con window.go.main.App.* (lo inyecta Wails).
"use strict";

const G = () => window.go.main.App;
const $ = (id) => document.getElementById(id);
let info = null;
let elegido = "prism";
let ops = { rendimiento: true, escritorio: true, servidor: true, ram: 4096 };
let volverA = "p-launcher";

function mostrar(id) {
  document.querySelectorAll(".pantalla").forEach((p) => p.classList.toggle("on", p.id === id));
  ajustar();
}

// Tamaño de diseño de cada lienzo (en px CSS).
const BASE = { grande: [880, 560], chico: [640, 480] };

// escalaNitida redondea la escala para que cada pixel de la fuente caiga en
// pixeles enteros de la pantalla (también con Windows al 125 % o 150 %).
// Si redondear achica demasiado, se usa la escala justa.
function escalaNitida(justa) {
  const dpr = window.devicePixelRatio || 1;
  const s = Math.floor(justa * dpr * 2 + 1e-6) / 2 / dpr;
  return s >= justa * 0.9 ? s : justa;
}

// La ventana toma el tamaño del lienzo a la escala nítida más grande que
// quepa cómodo en la pantalla (máx. 80 % del ancho y 70 % del alto libres,
// sin contar la barra de tareas). En pantallas chicas el lienzo se achica.
async function tamano(launcher) {
  const clase = launcher ? "chico" : "grande";
  $("lienzo").className = clase;
  const [w, h] = BASE[clase];
  const libreW = (screen.availWidth || 1280) * 0.8, libreH = (screen.availHeight || 720) * 0.7;
  const s = Math.min(escalaNitida(Math.min(libreW / w, libreH / h, 3)), libreW / w, libreH / h);
  const cw = Math.round(w * s), ch = Math.round(h * s);
  // Wails fija el tamaño de la ventana con borde y barra de título: se mide
  // cuánto ocupan y se corrige para que el contenido quede justo.
  let bw = 16, bh = 39;
  try {
    await G().Tamano(cw + bw, ch + bh);
    await new Promise((r) => setTimeout(r, 120));
    const dw = cw - window.innerWidth, dh = ch - window.innerHeight;
    if (Math.abs(dw) > 1 || Math.abs(dh) > 1) await G().Tamano(cw + bw + dw, ch + bh + dh);
  } catch (e) { /* sin ventana (pruebas) */ }
  ajustar();
  setTimeout(ajustar, 300);
}

// Escala el lienzo para que quepa entero en la ventana, centrado.
function ajustar() {
  const l = $("lienzo");
  const w = l.offsetWidth, h = l.offsetHeight;
  const s = escalaNitida(Math.min(window.innerWidth / w, window.innerHeight / h));
  const dpr = window.devicePixelRatio || 1;
  const x = Math.round((window.innerWidth - w * s) / 2 * dpr) / dpr;
  const y = Math.round((window.innerHeight - h * s) / 2 * dpr) / dpr;
  l.style.transform = `translate(${x}px, ${y}px) scale(${s})`;
}
window.addEventListener("resize", ajustar);

function textoGB(mb) { return (mb / 1024).toFixed(mb % 1024 ? 1 : 0) + " GB"; }

function pintarLaunchers(cont, compacto) {
  cont.innerHTML = "";
  for (const l of info.launchers) {
    const d = document.createElement("div");
    d.className = "la" + (l.id === elegido ? " sel" : "") + (l.encontrado ? "" : " no-hay");
    d.innerHTML = `<div class="nom">${l.nombre}</div><div class="tag">${l.encontrado ? '<i class="ok"></i>' : ""}${l.detalle}</div>`;
    d.title = l.nombre + " · " + l.detalle;
    if (l.encontrado) d.onclick = () => { elegido = l.id; pintarLaunchers(cont, compacto); };
    cont.appendChild(d);
  }
}

function pintarOpciones(cont) {
  const lista = [
    ["rendimiento", "Mods de rendimiento", "Sodium, Lithium, FerriteCore y más"],
  ];
  if (info.hayServer) lista.push(["servidor", "Agregar el server a la lista", ""]);
  cont.innerHTML = "";
  for (const [k, t, s] of lista) {
    const d = document.createElement("div");
    d.className = "op" + (ops[k] ? " on" : "");
    d.innerHTML = `<div class="ck"></div><span class="txt">${t} <small>${s}</small></span>`;
    d.onclick = () => { ops[k] = !ops[k]; d.classList.toggle("on", ops[k]); };
    cont.appendChild(d);
  }
}

function pintarRAM(cont) {
  const max = Math.max(4096, Math.min(16384, Math.floor((info.ramTotal || 8192) * 0.75 / 512) * 512));
  cont.innerHTML = `<div class="ram">Memoria para Minecraft
    <input type="range" min="2048" max="${max}" step="512" value="${ops.ram}" id="ram-${cont.id}">
    <span class="verde" id="ramv-${cont.id}">${textoGB(ops.ram)}</span>
    <span class="nota-ram">· tu PC tiene ${textoGB(info.ramTotal || 0)}</span></div>`;
  const r = $("ram-" + cont.id);
  r.oninput = () => { ops.ram = +r.value; $("ramv-" + cont.id).textContent = textoGB(ops.ram); };
}

async function arrancar() {
  info = await G().Inicio();
  const e = info.estado;
  ops = { rendimiento: e.rendimiento, escritorio: e.escritorio, servidor: e.servidor, ram: e.ram || 4096 };
  const hallados = info.launchers.filter((l) => l.encontrado).map((l) => l.id);
  elegido = hallados.includes(e.launcher) ? e.launcher : (hallados[0] || "prism");
  document.querySelectorAll(".v-paquete").forEach((s) => (s.textContent = info.version));

  if (info.modo === "launcher") {
    const auto = info.autoJugar;
    await abrirLauncher();
    if (auto) jugar();
    return;
  }
  tamano(info.modo !== "instalar");
  if (info.modo === "desinstalar") { volverA = null; mostrar("p-desinstalar"); return; }

  // Instalador
  pintarLaunchers($("launchers-i"));
  pintarOpciones($("opciones-i"));
  pintarRAM($("avanzado-i"));
  // Marcas LTR: la ruta se corta por el principio sin desordenarse.
  $("ruta-i").textContent = "\u200E" + info.carpeta + "\u200E";
  $("ruta-i").title = info.carpeta;
  $("b-instalar").textContent = e.instalado ? "Actualizar" : "Instalar";
  mostrar("p-instalar");
}

// ---------- Instalar ----------
let ultimo = "";
window.runtime.EventsOn("progreso", (p) => {
  $("barra").style.width = p.pct + "%";
  $("pct").textContent = p.pct + " %";
  const filas = (p.hecho || []).map((t) => `<div><i class="ok"></i>${t}</div>`);
  if (p.texto) { ultimo = p.texto; filas.push(`<div>» ${p.texto}</div>`); }
  $("lista").innerHTML = filas.slice(-12).join("");
  $("nota-l").textContent = p.texto || "";
});

async function instalar() {
  const nombre = info.launchers.find((l) => l.id === elegido).nombre;
  $("instalando-sub").textContent = "Instalando en " + nombre;
  $("lista").innerHTML = "";
  $("barra").style.width = "0";
  mostrar("p-instalando");
  const reloj = rotarConsejos();
  try {
    await G().Instalar({ launcher: elegido, ...ops, escritorio: true });
    clearInterval(reloj);
    $("listo-texto").innerHTML = "Dejamos un ícono CodeCraft III en tu escritorio.<br>" +
      (elegido === "prism" ? "Desde ahora, doble clic ahí y entras directo al server."
        : elegido === "modrinth" ? "Modrinth App va a importar el perfil: acepta y espera que termine."
        : "Desde ahí se abre el launcher con el perfil CodeCraft III elegido.") +
      (info.tienda ? "" : "<br>Este instalador se borra solo al cerrar: ya no lo necesitas.");
    mostrar("p-listo");
  } catch (err) {
    clearInterval(reloj);
    falla(err, instalar, "p-instalar");
  }
}

// Textos que se van turnando bajo la barra mientras se instala.
const CONSEJOS = [
  "Se va a crear un acceso directo CodeCraft III en tu escritorio.",
  "CodeCraft III va en un perfil aparte: tus mundos de siempre no se tocan.",
  "Cada mod se baja de su página oficial y se revisa que llegue completo.",
  "Desde el ícono del escritorio puedes Jugar, Reparar o Desinstalar.",
  "Cuando termine, doble clic en el ícono y entras directo al server.",
  "Si algo falla después, el botón Reparar lo deja como nuevo.",
];
function rotarConsejos() {
  let i = 0;
  const c = $("consejo");
  c.textContent = CONSEJOS[0];
  c.style.opacity = 1;
  return setInterval(() => {
    c.style.opacity = 0;
    setTimeout(() => { i = (i + 1) % CONSEJOS.length; c.textContent = CONSEJOS[i]; c.style.opacity = 1; }, 350);
  }, 4000);
}

function falla(err, reintentar, volver) {
  $("error-texto").textContent = String(err);
  $("b-reintentar").onclick = reintentar;
  $("b-error-volver").onclick = () => mostrar(volver);
  mostrar("p-error");
}

// ---------- Mini launcher ----------
async function abrirLauncher() {
  tamano(true);
  info = await G().Inicio();
  const e = info.estado;
  $("pie-l").textContent = "Se abre con " + info.nombreLauncher;
  $("estado-l").innerHTML = `<div>Versión ${info.version} · ` +
    (info.actualizar ? `<b>hay actualización</b>` : `<b>todo al día</b>`) + `</div>` +
    (info.hayServer ? `<div id="srv">Revisando el server…</div>` : "");
  $("b-jugar").textContent = info.actualizar ? "Actualizar y jugar" : "Jugar";
  $("nota-l").textContent = "";
  mostrar("p-launcher");
  if (info.hayServer) {
    const s = await G().EstadoServer();
    const span = $("srv");
    if (span) span.innerHTML = s.enLinea ? `Server en línea · ${s.jugadores}/${s.maximo} jugando` : `<span class="rojo-t">Server apagado</span>`;
  }
}

function bloquear(si) {
  ["b-jugar", "b-reparar", "b-opciones", "b-desinstalar"].forEach((id) => {
    if (si) $(id).setAttribute("disabled", ""); else $(id).removeAttribute("disabled");
  });
}

async function jugar() {
  if ($("b-jugar").hasAttribute("disabled")) return;
  bloquear(true);
  $("nota-l").textContent = "Abriendo " + info.nombreLauncher + "…";
  try {
    await G().Jugar();
    $("nota-l").textContent = "¡A jugar!";
  } catch (err) {
    bloquear(false);
    falla(err, () => { mostrar("p-launcher"); jugar(); }, "p-launcher");
  }
}

async function reparar() {
  if ($("b-reparar").hasAttribute("disabled")) return;
  bloquear(true);
  $("nota-l").textContent = "Revisando archivos…";
  try {
    await G().Reparar();
    bloquear(false);
    await abrirLauncher();
    $("nota-l").innerHTML = '<i class="ok"></i>Todo revisado y en orden';
  } catch (err) {
    bloquear(false);
    falla(err, () => { mostrar("p-launcher"); reparar(); }, "p-launcher");
  }
}

function abrirOpciones() {
  if ($("b-opciones").hasAttribute("disabled")) return;
  pintarLaunchers($("launchers-o"), true);
  pintarOpciones($("opciones-o"));
  pintarRAM($("avanzado-o"));
  mostrar("p-opciones");
}

async function guardarOpciones() {
  mostrar("p-launcher");
  bloquear(true);
  $("nota-l").textContent = "Aplicando cambios…";
  try {
    await G().Instalar({ launcher: elegido, ...ops, escritorio: true });
    bloquear(false);
    await abrirLauncher();
    $("nota-l").innerHTML = '<i class="ok"></i>Cambios guardados';
  } catch (err) {
    bloquear(false);
    falla(err, guardarOpciones, "p-launcher");
  }
}

// ---------- Desinstalar ----------
let guardarCapturas = false;
$("op-guardar").onclick = () => { guardarCapturas = !guardarCapturas; $("op-guardar").classList.toggle("on", guardarCapturas); };

async function desinstalar() {
  try {
    const aviso = await G().Desinstalar(guardarCapturas);
    $("adios-texto").textContent = aviso ? aviso : "Gracias por jugar. Puedes volver cuando quieras desde la página.";
    mostrar("p-adios");
  } catch (err) {
    falla(err, desinstalar, "p-launcher");
  }
}

// ---------- Botones ----------
$("b-instalar").onclick = instalar;
$("b-avanzado").onclick = () => $("avanzado-i").classList.toggle("on");
// Al terminar, el setup se cierra y le pasa la posta al launcher instalado
// (que lo borra). Si eso falla, se sigue en esta misma ventana.
$("b-cerrar").onclick = () => G().Terminar(false).catch(() => G().Salir());
$("b-jugar-ahora").onclick = () => G().Terminar(true).catch(async () => { await abrirLauncher(); jugar(); });
$("b-jugar").onclick = jugar;
$("b-reparar").onclick = reparar;
$("b-opciones").onclick = abrirOpciones;
$("b-desinstalar").onclick = () => { if (!$("b-desinstalar").hasAttribute("disabled")) mostrar("p-desinstalar"); };
$("b-des-cancelar").onclick = () => { if (volverA) mostrar(volverA); else G().Salir(); };
$("b-des-si").onclick = desinstalar;
$("b-adios").onclick = () => G().Salir();
$("b-opc-volver").onclick = () => mostrar("p-launcher");
$("b-opc-guardar").onclick = guardarOpciones;
$("b-carpeta").onclick = () => G().AbrirCarpetaJuego();
$("b-registro").onclick = () => G().AbrirRegistro();
$("b-registro-e").onclick = () => G().AbrirRegistro();

window.addEventListener("contextmenu", (e) => e.preventDefault());
ajustar();
arrancar().catch((err) => falla(err, () => location.reload(), "p-cargando"));
