const list = document.querySelector("#environment-list");
const count = document.querySelector("#environment-count");
const dialog = document.querySelector("#environment-dialog");
const form = document.querySelector("#environment-form");
const errorBox = document.querySelector("#form-error");
const saveButton = document.querySelector("#save-button");
const toast = document.querySelector("#toast");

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
  count.textContent = items.length;
  if (!items.length) {
    list.innerHTML = '<div class="empty-state"><div class="empty-icon">🌌</div><h3>Tu espacio está listo</h3><p>Aún no has registrado entornos. Puedes añadir uno cuando tengas un proveedor configurado.</p><button class="text-button" id="empty-add">＋ Registrar mi primer entorno</button></div>';
    document.querySelector("#empty-add").addEventListener("click", openDialog);
    return;
  }
  list.innerHTML = items.map(item => `
    <article class="env-card">
      <div class="env-icon">🐧</div>
      <div class="env-info"><h3>${escapeHTML(item.name)}</h3><p>${escapeHTML(item.provider)} · ${escapeHTML(item.reference)}</p></div>
      <span class="env-tag">Registrado</span>
    </article>`).join("");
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

document.querySelectorAll(".nav-link").forEach(link => {
  link.addEventListener("click", () => {
    document.querySelectorAll(".nav-link").forEach(item => item.classList.remove("active"));
    link.classList.add("active");
  });
});

loadEnvironments();
