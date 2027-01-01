// sheaf.js: nothing needs it. Without it the bars still resize (CSS), the tags
// page lists every tag, and the headings at the right close one by one.
(() => {
	// The theme's texts in the site's language; words.js has them, if it is not
	// English
	const word = (text) => globalThis.sheafWords?.[text] ?? text;

	// Remember the widths of the bars: CSS `resize` lets the reader drag them;
	// copy the width to a CSS property (which sizes the grid column) and keep it
	// for next time. A bar only resizes where it is a column of its own; on
	// narrower screens it keeps its CSS width.
	const root = document.documentElement;
	const MIN = 9, MAX = 30; // rem, as in style.css: a width follows the font size
	const clamp = (rem) => Math.min(MAX, Math.max(MIN, rem));
	// The browser gives a dragged width in px
	const toRem = (px) => +(parseFloat(px) / parseFloat(getComputedStyle(root).fontSize)).toFixed(3);

	// A site in one file has a bar for each page.
	const remember = (bars, property, key, media) => {
		const wide = window.matchMedia(media);

		// A stored width is only used if it is a plain length. An older sheaf
		// kept px.
		try {
			const width = localStorage.getItem(key);
			if (width && /^\d{1,4}(\.\d+)?(px|rem)$/.test(width)) {
				const rem = width.endsWith("px") ? toRem(width) : parseFloat(width);
				root.style.setProperty(property, clamp(rem) + "rem");
			}
		} catch { /* storage blocked: resizing still works */ }

		if (!("ResizeObserver" in window)) return;
		for (const bar of bars) watch(bar, bars, property, key, wide);
	};
	const watch = (bar, bars, property, key, wide) => {
		let timer;
		const save = () => {
			if (!wide.matches || !bar.style.width) return;
			try {
				localStorage.setItem(key, toRem(bar.style.width) + "rem");
			} catch { /* storage blocked */ }
		};
		new ResizeObserver(() => {
			if (!wide.matches) return;
			if (!bar.style.width) return; // not dragged yet
			for (const other of bars) if (other !== bar) other.style.width = "";
			root.style.setProperty(property, toRem(bar.style.width) + "rem");
			clearTimeout(timer);
			timer = setTimeout(save, 200); // not every frame of a drag
		}).observe(bar);
		bar.addEventListener("pointerup", () => {
			clearTimeout(timer);
			save();
		});
		wide.addEventListener("change", () => {
			if (!wide.matches) {
				clearTimeout(timer);
				bar.style.width = ""; // no longer a column: back to its CSS width
			}
		});
	};
	remember(document.querySelectorAll(".menu"), "--menu-width", "sheaf-menu-width", "(min-width: 48rem)");
	remember(document.querySelectorAll(":is(body, sheaf-page) > aside"), "--aside-width", "sheaf-aside-width", "(min-width: 72rem)");

	// The button above the headings at the right: close all parts, or open them
	// when none is open.
	for (const toggle of document.querySelectorAll(".toc-toggle")) {
		const parts = [...toggle.closest(".toc").querySelectorAll("li > details")];
		const show = () => {
			const open = parts.some((part) => part.open);
			toggle.dataset.value = open ? "open" : "closed";
			toggle.title = open ? word("Collapse all") : word("Expand all");
			toggle.setAttribute("aria-label", toggle.title);
		};
		toggle.addEventListener("click", () => {
			const open = !parts.some((part) => part.open);
			for (const part of parts) part.open = open;
			show();
		});
		for (const part of parts) part.addEventListener("toggle", show);
		toggle.hidden = false;
		show();
	}

	// Mark the heading that is being read: the last one that has reached the
	// place where a jump to it stops. The browser's own mark (CSS) is off then,
	// as it is often a heading ahead.
	for (const list of document.querySelectorAll(".toc > details > ul")) {
		const entries = [];
		for (const link of list.querySelectorAll("a")) {
			const heading = document.getElementById(decodeURIComponent(link.hash.slice(1)));
			if (heading) entries.push({ link, heading });
		}
		let marked;
		const mark = () => {
			if (!list.getClientRects().length) return; // closed, or of another page
			let now = 0;
			entries.forEach(({ heading }, i) => {
				const stop = parseFloat(getComputedStyle(heading).scrollMarginTop);
				if (heading.getBoundingClientRect().top <= stop + 2) now = i; // 2: rounding
			});
			// The last headings may not get that far: at the end of the page it is
			// the one that was chosen, or else the last
			if (root.scrollTop > 0 && root.scrollTop + root.clientHeight >= root.scrollHeight - 2) {
				const chosen = entries.findIndex(({ link }) => link.hash === location.hash);
				now = chosen > now ? chosen : entries.length - 1;
			}
			const link = entries[now].link;
			if (link === marked) return;
			marked?.removeAttribute("aria-current");
			link.setAttribute("aria-current", "location");
			marked = link;
		};
		if (entries.length) {
			list.style.setProperty("scroll-target-group", "none");
			for (const event of ["scroll", "resize", "hashchange", "load"]) {
				window.addEventListener(event, mark, { passive: true });
			}
			mark();
		}
	}

	// A button on each block of code, and each equation on lines of its own, that
	// copies it. Browsers only have a clipboard on https and localhost.
	if (navigator.clipboard) {
		const addCopy = (box, text) => {
			const button = document.createElement("button");
			button.type = "button";
			button.className = "copy-code";
			button.innerHTML = '<span class="icon copy"></span>';
			const say = (text, value) => {
				button.title = word(text);
				button.setAttribute("aria-label", button.title);
				button.dataset.value = value;
			};
			say("Copy", "copy");
			let timer;
			button.addEventListener("click", async () => {
				try {
					await navigator.clipboard.writeText(text());
					say("Copied", "copied");
				} catch {
					say("Could not copy", "failed");
				}
				clearTimeout(timer);
				timer = setTimeout(say, 2000, "Copy", "copy");
			});
			box.append(button);
		};
		const wrap = (block, name) => {
			const box = document.createElement("div");
			box.className = name;
			block.replaceWith(box);
			box.append(block);
			return box;
		};
		// A new line at the end would make a terminal run a command at once, so
		// those of a shell have none, and neither has code without a name.
		const shells = /shell|bash|[zkc]sh$|fish|console|terminal|batch|^(bat|cmd|nu)$|\.(sh|ps1|bat|cmd)$/i;
		for (const code of document.querySelectorAll("main pre > code")) {
			const pre = code.parentElement;
			// The box is there when the language is named
			const box = pre.closest(".code-box") ?? wrap(pre, "code-box");
			const name = box.dataset.name;
			const end = name && !shells.test(name) ? "\n" : "";
			addCopy(box, () => code.textContent.replace(/\n$/, "") + end);
		}
		for (const block of document.querySelectorAll("main .math-block[data-tex]")) {
			addCopy(wrap(block, "math-box"), () => block.dataset.tex + "\n");
		}
	}

	// The tab that the reader opens, such as the one for their system, opens in
	// every set that has it, on this page and the next ones. Of two in the same
	// set, the last one wins.
	const tabs = [...document.querySelectorAll(".code-tabs > label > input")];
	if (tabs.length) {
		const open = (name) => {
			for (const tab of tabs) if (tab.value === name) tab.checked = true;
		};
		let opened = [];
		try {
			const kept = JSON.parse(localStorage.getItem("sheaf-tabs"));
			if (Array.isArray(kept)) opened = kept;
		} catch { /* storage blocked: tabs still open */ }
		opened.forEach(open);
		for (const tab of tabs) {
			tab.addEventListener("change", () => {
				// Sets above may get longer or shorter; this one stays in its place
				const top = tab.parentElement.getBoundingClientRect().top;
				open(tab.value);
				window.scrollBy({ top: tab.parentElement.getBoundingClientRect().top - top, behavior: "instant" });
				opened = [...opened.filter((name) => name !== tab.value), tab.value].slice(-30);
				try {
					localStorage.setItem("sheaf-tabs", JSON.stringify(opened));
				} catch { /* not kept */ }
			});
		}
	}

	// A button on each diagram that opens it over the whole window. There the
	// wheel, two fingers, the buttons, and + and - zoom; a drag and the arrows
	// move it; 0 shows all of it again; Esc closes it.
	let openDiagram;
	const makeViewer = () => {
		const viewer = document.createElement("dialog");
		viewer.className = "diagram-viewer";
		viewer.setAttribute("aria-label", word("Diagram"));
		viewer.tabIndex = -1; // can have the focus, for the keys
		const stage = document.createElement("div");
		stage.className = "diagram";
		const tools = document.createElement("div");
		tools.className = "viewer-tools";
		viewer.append(tools, stage);
		document.body.append(viewer);

		// The picture fills the window, and its viewBox is the part that shows:
		// the point in the middle, and how many px a unit of the diagram takes.
		let svg, all, x, y, scale, fitting;
		const draw = () => {
			const { width, height } = svg.getBoundingClientRect();
			if (!width || !height) return;
			if (fitting) {
				x = all.x + all.width / 2;
				y = all.y + all.height / 2;
				scale = .95 * Math.min(width / all.width, height / all.height);
			}
			const w = width / scale, h = height / scale;
			svg.setAttribute("viewBox", `${x - w / 2} ${y - h / 2} ${w} ${h}`);
		};
		const fit = () => {
			fitting = true;
			draw();
		};
		const move = (dx, dy) => {
			fitting = false;
			// Some of the diagram stays in the window
			x = Math.min(all.x + all.width, Math.max(all.x, x - dx / scale));
			y = Math.min(all.y + all.height, Math.max(all.y, y - dy / scale));
			draw();
		};
		// Zoom around a place in the window, which stays where it is
		const zoom = (factor, clientX, clientY) => {
			const box = svg.getBoundingClientRect();
			const dx = clientX === undefined ? 0 : clientX - box.left - box.width / 2;
			const dy = clientY === undefined ? 0 : clientY - box.top - box.height / 2;
			const smallest = .5 * Math.min(box.width / all.width, box.height / all.height);
			const next = Math.min(Math.max(8, 4 * smallest), Math.max(smallest, scale * factor));
			fitting = false;
			x += dx / scale - dx / next;
			y += dy / scale - dy / next;
			scale = next;
			draw();
		};

		for (const [name, label, run] of [
			["zoom-out", "Zoom out", () => zoom(1 / 1.5)],
			["zoom-in", "Zoom in", () => zoom(1.5)],
			["fit", "Show all", fit],
			["close", "Close", () => viewer.close()],
		]) {
			const button = document.createElement("button");
			button.type = "button";
			button.title = word(label);
			button.setAttribute("aria-label", button.title);
			button.innerHTML = `<span class="icon ${name}"></span>`;
			button.addEventListener("click", run);
			tools.append(button);
		}

		viewer.addEventListener("wheel", (event) => {
			event.preventDefault(); // neither the page nor the browser's own zoom
			const step = event.deltaY * (event.deltaMode ? 16 : 1); // lines, or px
			// Two fingers on a touchpad come as small steps with Ctrl
			zoom(Math.exp(-step * (event.ctrlKey ? .01 : .002)), event.clientX, event.clientY);
		}, { passive: false });

		viewer.addEventListener("keydown", (event) => {
			if (event.ctrlKey || event.metaKey || event.altKey) return;
			const run = {
				"+": () => zoom(1.5), "=": () => zoom(1.5), "-": () => zoom(1 / 1.5), 0: fit,
				ArrowLeft: () => move(80, 0), ArrowRight: () => move(-80, 0),
				ArrowUp: () => move(0, 80), ArrowDown: () => move(0, -80),
			}[event.key];
			if (!run) return;
			event.preventDefault();
			run();
		});

		// One finger or the mouse moves it. Two also zoom, by how far they part.
		const fingers = new Map();
		const grip = () => {
			const [a, b = a] = fingers.values();
			return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2, apart: Math.hypot(a.x - b.x, a.y - b.y) };
		};
		stage.addEventListener("pointerdown", (event) => {
			if (event.button === 0 && fingers.size < 2) fingers.set(event.pointerId, { x: event.clientX, y: event.clientY });
		});
		stage.addEventListener("pointermove", (event) => {
			if (!fingers.has(event.pointerId)) return;
			stage.setPointerCapture(event.pointerId); // only now: a click still follows a link
			const before = grip();
			fingers.set(event.pointerId, { x: event.clientX, y: event.clientY });
			const after = grip();
			move(after.x - before.x, after.y - before.y);
			if (before.apart && after.apart) zoom(after.apart / before.apart, after.x, after.y);
		});
		for (const event of ["pointerup", "pointercancel", "lostpointercapture"]) {
			window.addEventListener(event, ({ pointerId }) => fingers.delete(pointerId));
		}
		stage.addEventListener("dragstart", (event) => event.preventDefault());
		window.addEventListener("resize", () => viewer.open && draw());
		viewer.addEventListener("close", () => {
			fingers.clear();
			stage.replaceChildren();
		});

		return (picture) => {
			svg = picture.cloneNode(true);
			svg.removeAttribute("style"); // the width that it has in the text
			const box = picture.viewBox.baseVal;
			all = { x: box.x, y: box.y, width: box.width, height: box.height };
			stage.replaceChildren(svg);
			viewer.showModal();
			viewer.focus(); // not its first button
			fit();
		};
	};
	for (const diagram of document.querySelectorAll("main .diagram")) {
		const picture = diagram.querySelector("svg[viewBox]");
		if (!picture) continue;
		const button = document.createElement("button");
		button.type = "button";
		button.className = "open-diagram";
		button.title = word("Full screen");
		button.setAttribute("aria-label", word("Show the diagram in full screen"));
		button.innerHTML = '<span class="icon full-screen"></span>';
		button.addEventListener("click", () => {
			openDiagram ??= makeViewer();
			openDiagram(picture);
		});
		diagram.append(button);
	}

	// The tags page: show only the tags with the typed text in their name. It is
	// written as a tag is: "#Open BSD" finds open-bsd.
	const filter = document.querySelector(".tag-filter");
	if (filter) {
		const tags = [...document.querySelectorAll(".all-tags li")];
		const none = document.querySelector(".no-tags");
		const apply = () => {
			const text = filter.value.trim().toLowerCase().replace(/^#/, "").replace(/\s+/g, "-");
			for (const tag of tags) {
				tag.hidden = !tag.querySelector("a").firstChild.textContent.trim().includes(text);
			}
			none.hidden = tags.some((tag) => !tag.hidden);
		};
		filter.addEventListener("input", apply);
		filter.hidden = false;
		apply(); // the browser may bring back what was typed before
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
