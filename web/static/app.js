// Copiar para a área de transferência. Funciona também em http:// na rede
// local, onde navigator.clipboard não está disponível.
function copiar(texto, botao) {
  const feito = () => {
    if (!botao) return;
    if (botao.classList.contains("icone-copiar")) {
      botao.classList.add("copiado");
      setTimeout(() => botao.classList.remove("copiado"), 1500);
      return;
    }
    const orig = botao.textContent;
    botao.textContent = "Copiado ✔";
    setTimeout(() => (botao.textContent = orig), 1500);
  };
  if (navigator.clipboard && window.isSecureContext) {
    navigator.clipboard.writeText(texto).then(feito, () => copiarFallback(texto, feito));
  } else {
    copiarFallback(texto, feito);
  }
}

function copiarFallback(texto, feito) {
  const ta = document.createElement("textarea");
  ta.value = texto;
  ta.setAttribute("readonly", "");
  ta.style.position = "fixed";
  ta.style.opacity = "0";
  document.body.appendChild(ta);
  ta.select();
  try { document.execCommand("copy"); feito(); } catch (e) { alert(texto); }
  ta.remove();
}

function toast(msg, tipo) {
  const t = document.getElementById("toast");
  if (!t) return alert(msg);
  t.textContent = msg;
  t.classList.toggle("sucesso", tipo === "ok");
  t.classList.add("on");
  clearTimeout(t._timer);
  t._timer = setTimeout(() => t.classList.remove("on"), 3500);
}

// Erros enviados pelo servidor via cabeçalho HX-Trigger: {"erro": "..."}
document.addEventListener("erro", (ev) => toast(ev.detail.value || "Algo deu errado."));
document.addEventListener("ok", (ev) => toast("✔ " + ev.detail.value, "ok"));
document.addEventListener("htmx:responseError", () => toast("Erro no servidor. Tente de novo."));
document.addEventListener("htmx:sendError", () => toast("Sem conexão com o servidor."));

function abrirModal(id) {
  const d = document.getElementById(id);
  d.showModal();
  const campo = d.querySelector("input:not([type=hidden]), select, textarea");
  if (campo) campo.focus();
}

// Contagem regressiva até o pedido fechar sozinho.
function atualizarTimers() {
  document.querySelectorAll("[data-fecha]").forEach((el) => {
    const falta = Math.round((new Date(el.dataset.fecha) - Date.now()) / 1000);
    const alvo = el.querySelector(".contagem") || el;
    if (falta <= 0) {
      alvo.textContent = "fechado";
      el.classList.add("acabou");
      if (el.hasAttribute("data-recarregar") && !el.dataset.recarregou) {
        el.dataset.recarregou = "1";
        setTimeout(() => location.reload(), 1500);
      }
      return;
    }
    const h = Math.floor(falta / 3600), m = Math.floor((falta % 3600) / 60), s = falta % 60;
    alvo.textContent = h > 0 ? `faltam ${h}h ${String(m).padStart(2, "0")}min`
      : m >= 5 ? `faltam ${m} min`
      : `faltam ${m}:${String(s).padStart(2, "0")}`;
    el.classList.toggle("urgente", falta < 300);
  });
}
setInterval(atualizarTimers, 1000);
document.addEventListener("DOMContentLoaded", atualizarTimers);

// Menus da barra do topo (sino, configurações): fecha ao clicar fora, com Esc,
// e só um aberto por vez.
document.addEventListener("click", (ev) => {
  document.querySelectorAll("details.menu-topo[open]").forEach((d) => {
    if (!d.contains(ev.target)) d.open = false;
  });
});
document.addEventListener("keydown", (ev) => {
  if (ev.key === "Escape") document.querySelectorAll("details.menu-topo[open]").forEach((d) => (d.open = false));
});
