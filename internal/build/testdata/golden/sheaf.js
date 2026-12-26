// sheaf.js: the only script, and nothing needs it. Without it the sidebar
// still resizes (CSS) and the A–Z page is the search.
(() => {
	// Remember the sidebar width: CSS `resize` lets the reader drag it; copy
	// the width to --menu (which sizes the grid column) and keep it for next
	// time. Only the wide layout has a resizable sidebar; the narrow drawer
	// keeps its CSS width.
	const root = document.documentElement;
	const menu = document.querySelector(".menu");
	const wide = window.matchMedia("(min-width: 60rem)");
	const MIN = 144, MAX = 480;

	// A stored width is only used if it is a plain px length in range.
	const clamp = (px) => Math.min(MAX, Math.max(MIN, px));
	try {
		const width = localStorage.getItem("sheaf-menu-width");
		if (width && /^\d{2,4}(\.\d+)?px$/.test(width)) {
			root.style.setProperty("--menu", clamp(parseFloat(width)) + "px");
		}
	} catch { /* storage blocked: resizing still works */ }

	if (menu && "ResizeObserver" in window) {
		let timer;
		const save = () => {
			if (!wide.matches || !menu.style.width) return;
			try {
				localStorage.setItem("sheaf-menu-width", menu.style.width);
			} catch { /* storage blocked */ }
		};
		new ResizeObserver(() => {
			if (!wide.matches) return;
			if (!menu.style.width) return; // not dragged yet
			root.style.setProperty("--menu", menu.style.width);
			clearTimeout(timer);
			timer = setTimeout(save, 200); // not every frame of a drag
		}).observe(menu);
		menu.addEventListener("pointerup", () => {
			clearTimeout(timer);
			save();
		});
		wide.addEventListener("change", () => {
			if (!wide.matches) {
				clearTimeout(timer);
				menu.style.width = ""; // the drawer keeps its CSS width
			}
		});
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
		js.onload = () => new PagefindUI({
			element: "#search",
			showSubResults: true,
			bundlePath: base,
		});
		js.onerror = () => search.remove(); // not indexed: no dead search box
		document.head.append(js);
	}
})();
