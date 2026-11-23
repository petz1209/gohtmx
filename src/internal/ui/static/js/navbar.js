// --- navbar ------------------------------------------------------------------
// markup: templates/partials/navbar.html
// A click on a .nav-toggle opens/closes its .nav-item (CSS shows the dropdown
// via .nav-item.open). Open siblings on the same level close, a click outside
// the navbar or Escape closes everything.
// Listeners sit on document (event delegation), so a navbar swapped in by htmx
// works without re-binding.

// closeNavItem closes an item and all open items below it.
function closeNavItem(item) {
  [item, ...item.querySelectorAll(".nav-item.open")].forEach((el) => {
    el.classList.remove("open");
    el.querySelector(":scope > .nav-toggle")?.setAttribute("aria-expanded", "false");
  });
}

document.addEventListener("click", (e) => {
  // mobile: burger shows/hides the whole menu
  const burger = e.target.closest(".navbar-burger");
  if (burger) {
    const open = burger.closest(".navbar").classList.toggle("open");
    burger.setAttribute("aria-expanded", String(open));
    return;
  }

  const toggle = e.target.closest(".nav-toggle");
  if (toggle) {
    const item = toggle.closest(".nav-item");
    const wasOpen = item.classList.contains("open");

    for (const sibling of item.parentElement.children) {
      if (sibling !== item && sibling.classList.contains("open")) closeNavItem(sibling);
    }
    if (wasOpen) {
      closeNavItem(item);
    } else {
      item.classList.add("open");
      toggle.setAttribute("aria-expanded", "true");
    }
    return;
  }

  // click anywhere outside the navbar closes all dropdowns
  if (!e.target.closest(".navbar")) {
    document.querySelectorAll(".nav-menu > .nav-item.open").forEach(closeNavItem);
  }
});

document.addEventListener("keydown", (e) => {
  if (e.key !== "Escape") return;
  const open = document.querySelector(".nav-menu > .nav-item.open");
  if (!open) return;
  closeNavItem(open);
  open.querySelector(":scope > .nav-toggle")?.focus(); // keyboard users stay in place
});