// Client-side search over commands.json, generated from commands/*.yaml by `cmdbook export`.
const $ = (s) => document.querySelector(s);
const usage = JSON.parse(localStorage.getItem("cmdbook-usage") || "{}");
let all = [];
let tech = "";

const keyOf = (c) => c.tech + "\0" + c.cmd;

function score(c, terms) {
  const hay = [c.tech, c.cmd, c.desc, (c.tags || []).join(" "), c.note || ""].join(" ").toLowerCase();
  let total = 0;
  for (const t of terms) {
    if (c.tech === t) total += 10;
    else if (new RegExp("(^|[^\\p{L}\\p{N}])" + t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"), "u").test(hay)) total += 7;
    else if (hay.includes(t)) total += 5;
    else return -1;
  }
  return total + 3 * Math.min(usage[keyOf(c)] || 0, 10);
}

function render() {
  const terms = $("#q").value.toLowerCase().split(/\s+/).filter(Boolean);
  const hits = all
    .filter((c) => !tech || c.tech === tech)
    .map((c) => [c, score(c, terms)])
    .filter(([, s]) => s >= 0)
    .sort((a, b) => b[1] - a[1]);
  $("#count").textContent = `${hits.length} comando${hits.length === 1 ? "" : "s"}`;
  $("#results").replaceChildren(...hits.slice(0, 50).map(([c]) => row(c)));
}

function row(c) {
  const li = $("#row").content.firstElementChild.cloneNode(true);
  li.querySelector(".cmd").textContent = c.cmd;
  li.querySelector(".desc").textContent = c.desc;
  const meta = li.querySelector(".meta");
  if (c.danger) {
    li.classList.add("danger");
    const w = document.createElement("span");
    w.className = "warn";
    w.textContent = "⚠ peligroso · ";
    meta.append(w);
  }
  meta.append(`${c.tech}${c.tags ? " · " + c.tags.join(", ") : ""}`);
  li.querySelector(".copy").addEventListener("click", async (e) => {
    if (c.danger && !confirm(`Este comando puede borrar datos o historial:\n\n${c.cmd}\n\n¿Copiar igualmente?`)) return;
    await navigator.clipboard.writeText(c.cmd);
    usage[keyOf(c)] = (usage[keyOf(c)] || 0) + 1;
    localStorage.setItem("cmdbook-usage", JSON.stringify(usage));
    e.target.textContent = "✓ Copiado";
    setTimeout(() => (e.target.textContent = "Copiar"), 1500);
  });
  return li;
}

function renderTechs() {
  const techs = ["", ...new Set(all.map((c) => c.tech))];
  $("#techs").replaceChildren(...techs.map((t) => {
    const b = document.createElement("button");
    b.type = "button";
    b.textContent = t || "todas";
    b.setAttribute("aria-pressed", String(t === tech));
    b.addEventListener("click", () => { tech = t; renderTechs(); render(); });
    return b;
  }));
}

fetch("commands.json")
  .then((r) => r.json())
  .then((data) => { all = data; renderTechs(); render(); })
  .catch(() => ($("#count").textContent = "No se pudo cargar el catálogo."));
$("#q").addEventListener("input", render);
