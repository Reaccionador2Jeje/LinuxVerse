const list = document.querySelector("#environment-list");
const count = document.querySelector("#environment-count");
const dialog = document.querySelector("#environment-dialog");
const form = document.querySelector("#environment-form");
const errorBox = document.querySelector("#form-error");
const saveButton = document.querySelector("#save-button");
const toast = document.querySelector("#toast");
const providerStatus = document.querySelector("#provider-status");
let providerActions = {};
let environmentItems = [];

function showToast(message) {
  toast.textContent = message;
  toast.classList.add("show");
  window.setTimeout(() => toast.classList.remove("show"), 2800);
}

function escapeHTML(value) {
  return String(value).replace(/[&<>"']/g, char => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
  })[char]);
}

function renderEnvironments(items) {
  environmentItems = items;
  count.textContent = items.length;
  if (!items.length) {
    list.innerHTML = '<div class="empty-state"><div class="empty-icon">🌌</div><h3>Tu espacio está listo</h3><p>Aún no has registrado entornos. Puedes añadir uno cuando tengas un proveedor configurado.</p><button class="text-button" id="empty-add">＋ Registrar mi primer entorno</button></div>';
    document.querySelector("#empty-add").addEventListener("click", openDialog);
    return;
  }
  const labels = {start:"Iniciar",stop:"Detener",restart:"Reiniciar",resume:"Reanudar",shutdown:"Apagar",reboot:"Reiniciar"};
  list.innerHTML = items.map(item => {
    const actions = providerActions[item.provider] || [];
    const buttons = actions.map(action => `<button class="env-action ${["stop","restart","shutdown","reboot"].includes(action) ? "env-action-confirm" : ""}" data-environment="${escapeHTML(item.name)}" data-action="${action}">${labels[action] || action}</button>`).join("");
    return `
    <article class="env-card">
      <div class="env-icon">🐧</div>
      <div class="env-info"><h3>${escapeHTML(item.name)}</h3><p>${escapeHTML(item.provider)} · ${escapeHTML(item.reference)}</p></div>
      <div class="env-controls">${buttons || '<span class="env-tag">Solo lectura</span>'}</div>
    </article>`;
  }).join("");
  list.querySelectorAll(".env-action").forEach(button => {
    button.addEventListener("click", () => performEnvironmentAction(button.dataset.environment, button.dataset.action, button));
  });
}

async function loadProviderStatus() {
  try {
    const response = await fetch("/api/providers");
    if (!response.ok) throw new Error("No se pudo consultar el estado de los proveedores.");
    const items = await response.json();
    providerActions = Object.fromEntries(items.map(item => [item.id, item.actions || []]));
    providerStatus.textContent = items.map(item => `${item.id}: ${item.available ? "disponible" : "no disponible"}`).join(" · ");
    renderEnvironments(environmentItems);
  } catch (error) {
    providerStatus.textContent = error.message;
  }
}

async function syncProvider(provider, button) {
  const original = button.textContent;
  button.disabled = true;
  button.textContent = "Descubriendo…";
  try {
    const response = await fetch("/api/environments/sync", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({provider})
    });
    if (!response.ok) throw new Error(await response.text() || "No se pudo sincronizar el proveedor.");
    const result = await response.json();
    await loadEnvironments();
    showToast(`${provider}: ${result.imported} importados, ${result.skipped} ya registrados.`);
  } catch (error) {
    showToast(error.message);
  } finally {
    button.disabled = false;
    button.textContent = original;
  }
}

async function performEnvironmentAction(environment, action, button) {
  const needsConfirmation = ["stop","restart","shutdown","reboot"].includes(action);
  if (needsConfirmation && !window.confirm(`¿Confirmas la acción "${action}" sobre "${environment}"? Puede interrumpir tareas en ejecución.`)) return;
  const original = button.textContent;
  button.disabled = true;
  button.textContent = "Enviando…";
  try {
    const response = await fetch("/api/environments/action", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify({environment, action, confirm: needsConfirmation})
    });
    if (!response.ok) throw new Error(await response.text() || "No se pudo ejecutar la acción.");
    const result = await response.json();
    showToast(`Solicitud ${result.action} aceptada para ${result.environment}. Comprueba su estado en el proveedor.`);
  } catch (error) {
    showToast(error.message);
  } finally {
    button.disabled = false;
    button.textContent = original;
  }
}

async function loadNodeInventory() {
  const status = document.querySelector("#node-inventory-status");
  try {
    const response = await fetch("https://linuxverse-api.cristopheriguaran-7.workers.dev/api/nodes/stats");
    if (!response.ok) throw new Error("El registro central no está disponible.");
    const data = await response.json();
    document.querySelector("#node-total").textContent = data.total ?? 0;
    document.querySelector("#node-online").textContent = data.online ?? 0;
    document.querySelector("#node-incus").textContent = data.provider_nodes?.incus ?? 0;
    document.querySelector("#node-opennebula").textContent = data.provider_nodes?.opennebula ?? 0;
    status.textContent = "Datos agregados del registro central · actualizado " + new Date(data.timestamp).toLocaleTimeString();
  } catch (error) {
    status.textContent = error.message + " El inventario aparecerá cuando la API esté desplegada.";
  }
}

async function loadEnvironments() {
  try {
    const response = await fetch("/api/environments");
    if (!response.ok) throw new Error("No se pudo cargar tu lista de entornos.");
    renderEnvironments(await response.json());
  } catch (error) {
    list.innerHTML = '<div class="empty-state"><h3>No se pudo conectar con LinuxVerse Core</h3><p>Comprueba que LinuxVerse Home siga ejecutándose en tu equipo.</p></div>';
    count.textContent = "—";
  }
}

function openDialog() {
  errorBox.textContent = "";
  dialog.showModal();
  document.querySelector("#env-name").focus();
}
function closeDialog() { dialog.close(); }

document.querySelector("#open-dialog").addEventListener("click", openDialog);
document.querySelector("#close-dialog").addEventListener("click", closeDialog);
document.querySelector("#cancel-dialog").addEventListener("click", closeDialog);
document.querySelector("#empty-add").addEventListener("click", openDialog);

form.addEventListener("submit", async event => {
  event.preventDefault();
  errorBox.textContent = "";
  saveButton.disabled = true;
  saveButton.textContent = "Guardando…";
  const data = Object.fromEntries(new FormData(form).entries());
  try {
    const response = await fetch("/api/environments", {
      method: "POST",
      headers: {"Content-Type": "application/json"},
      body: JSON.stringify(data)
    });
    if (!response.ok) {
      const message = await response.text();
      throw new Error(message || "No se pudo guardar el entorno.");
    }
    renderEnvironments(await response.json());
    form.reset();
    closeDialog();
    showToast("Entorno registrado correctamente.");
  } catch (error) {
    errorBox.textContent = error.message;
  } finally {
    saveButton.disabled = false;
    saveButton.textContent = "Guardar entorno";
  }
});

document.querySelector("#sync-incus").addEventListener("click", event => syncProvider("incus", event.currentTarget));
document.querySelector("#sync-opennebula").addEventListener("click", event => syncProvider("opennebula", event.currentTarget));

document.querySelectorAll(".nav-link").forEach(link => {
  link.addEventListener("click", () => {
    document.querySelectorAll(".nav-link").forEach(item => item.classList.remove("active"));
    link.classList.add("active");
  });
});

loadEnvironments();
loadProviderStatus();

loadNodeInventory();
