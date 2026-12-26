// sheaf.js: the only script, and nothing needs it. Without it the sidebar
// still resizes (CSS) and the A–Z page is the search.

// Remember the sidebar width: CSS `resize` lets the reader drag it; copy the
// width to --menu (which sizes the grid column) and keep it for next time.
const root = document.documentElement;
const menu = document.querySelector(".menu");
try {
	const width = localStorage.getItem("sheaf-menu-width");
	if (width) root.style.setProperty("--menu", width);
} catch { /* storage blocked: resizing still works */ }
if (menu && "ResizeObserver" in window) {
	new ResizeObserver(() => {
		if (!menu.style.width) return; // not dragged yet
		root.style.setProperty("--menu", menu.style.width);
		try {
			localStorage.setItem("sheaf-menu-width", menu.style.width);
		} catch { /* storage blocked */ }
	}).observe(menu);
}

// Search: with `search = "pagefind"`, load Pagefind's UI into #search once
// the site has been indexed (`pagefind --site public`).
const search = document.getElementById("search");
if (search) {
	const base = search.dataset.pagefind;
	const css = document.createElement("link");
	css.rel = "stylesheet";
	css.href = base + "pagefind-ui.css";
	document.head.append(css);
	const js = document.createElement("script");
	js.src = base + "pagefind-ui.js";
	js.onload = () => new PagefindUI({ element: "#search", showSubResults: true });
	document.head.append(js);
}
