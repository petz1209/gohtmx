
// --- htmx config -------------------------------------------------------------
// By default htmx does not swap 4xx/5xx answers. We allow it, because for htmx
// requests the server answers errors with a small error box
// (Partials.RenderError, templates/partials/error-fragment.html).
// error: true -> htmx:responseError still fires (e.g. for a toast).
htmx.config.responseHandling = [
  { code: "204", swap: false },
  { code: "[23]..", swap: true },
  { code: "[45]..", swap: true, error: true },
  { code: "...", swap: false },
];

// handling toast ui logics
const TOASTKINDS = ["success", "error", "info", "warm", "danger"]
// listen to a custom event triggert by the header HX-Trigger
document.addEventListener("show-toast", (e) => {
  const kind =TOASTKINDS.includes(e.detail.kind) ? e.detail.kind : "info";

  const toast = document.getElementById("toast-template").content.firstElementChild.cloneNode(true);
  toast.classList.add("toast-" + kind);
  if (kind === "error") toast.setAttribute("role", "alert"); // Fehler sofort vorlesen
  toast.querySelector(".toast-msg").textContent = e.detail.msg; // textContent: kein HTML

  document.getElementById("toasts").append(toast);
  const remove = () => toast.remove();
  setTimeout(remove, kind === "error" ? 8000 : 4000);
  toast.addEventListener("click", remove);
});
