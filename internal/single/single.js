// single.js: for a site in one file. The pages change without it; this marks the
// open page in the menus, and gives the window its title.
(() => {
	const pages = [...document.querySelectorAll("sheaf-page")];
	const menu = document.querySelector("body > .menu");
	const links = [...document.querySelectorAll('body > :is(header, .menu) a[href^="#"]')];
	const named = (hash) => {
		try {
			return decodeURIComponent(hash.slice(1));
		} catch {
			return hash.slice(1); // a lone %
		}
	};

	let open;
	const show = () => {
		const page = document.getElementById(named(location.hash))?.closest("sheaf-page") ?? pages[0];
		if (menu?.matches(":popover-open")) menu.hidePopover();
		if (page === open) return;
		open = page;
		document.title = page.dataset.title;
		const id = page.querySelector("main").id;
		for (const link of links) {
			if (named(link.hash) === id && !link.matches(".site-name")) link.setAttribute("aria-current", "page");
			else link.removeAttribute("aria-current");
		}
		const here = menu?.querySelector("[aria-current]");
		for (const part of menu?.querySelectorAll("details") ?? []) part.open = part.contains(here);
		// The section of the page, in the top bar: both have the same link
		const branch = [...menu?.querySelectorAll(":scope > ul > li") ?? []].find((item) => item.contains(here));
		for (const link of document.querySelectorAll("body > header nav:not(.site-links) > ul > li > a")) {
			const first = branch?.querySelector("details a");
			if (first && link.hash === first.hash) link.setAttribute("aria-current", "true");
		}
	};
	addEventListener("hashchange", show);
	show();
})();
