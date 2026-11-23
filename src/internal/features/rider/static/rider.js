document.addEventListener("htmx:afterRequest", (e) => {
  const row = e.detail.elt.closest("#rider-rows tr");
  if (!row || !e.detail.successful) return;
  document.querySelector("#rider-rows tr.selected")?.classList.remove("selected");
  row.classList.add("selected");
});

