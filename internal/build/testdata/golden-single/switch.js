// The reader's mode, temperature and style, kept by their browser. Only pages
// with "switches" in sheaf.toml load this. It runs in <head>, before the page is
// painted, so that the page does not flash. Without it the buttons stay hidden.
(() => {
	const root = document.documentElement;
	// The theme's texts in the site's language; words.js has them, if it is not
	// English
	const word = (text) => globalThis.sheafWords?.[text] ?? text;
	const { switches: offered, styles, temperatures } = document.currentScript.dataset;
	const values = {
		mode: ["system", "light", "dark"],
		temperature: temperatures.split(" "),
		style: styles.split(" "),
	};

	const current = (name) => root.dataset[name] ?? "system";

	function apply(name, value) {
		if (value === "system") delete root.dataset[name];
		else root.dataset[name] = value;
	}

	// Storage may be blocked: a choice then lasts for one page
	function choose(name, value) {
		apply(name, value);
		try {
			localStorage.setItem(`sheaf-${name}`, value);
		} catch { }
		colorBars();
		show();
	}

	// The buttons and their lists, which say what the choice is now
	let buttons = [];
	let choices = [];

	function show() {
		for (const button of buttons) {
			const { name, label } = button.dataset;
			button.dataset.value = current(name);
			button.setAttribute("aria-label", `${label}: ${name === "style" ? current(name) : word(current(name))}`);
		}
		for (const input of choices) input.checked = input.value === current(input.name);
	}

	// The browser's own bars take the page's background
	function colorBars() {
		const color = getComputedStyle(root).getPropertyValue("--bg-primary").trim();
		for (const meta of document.querySelectorAll('meta[name="theme-color"]')) {
			meta.content = color;
		}
	}

	for (const name of offered.split(" ")) {
		try {
			const value = localStorage.getItem(`sheaf-${name}`);
			if (values[name].includes(value)) apply(name, value);
		} catch { }
	}

	// A press takes the next choice. The one for the styles opens its list
	// instead: there can be many.
	function setUpButton(button) {
		const { name } = button.dataset;
		if (name === "style") return;
		button.addEventListener("click", () => {
			const next = (values[name].indexOf(current(name)) + 1) % values[name].length;
			choose(name, values[name][next]);
		});
	}

	document.addEventListener("DOMContentLoaded", () => {
		const switches = document.querySelector(".switches");
		if (!switches) return; // a page.html of the site's own
		buttons = [...switches.querySelectorAll("button[data-name]")];
		choices = [...switches.querySelectorAll('input[type="radio"]')];
		buttons.forEach(setUpButton);
		for (const input of choices) {
			input.addEventListener("change", () => choose(input.name, input.value));
		}
		show();
		switches.hidden = false;
		const settings = document.querySelector(".settings-menu");
		if (settings) settings.hidden = false;
	});
	addEventListener("load", colorBars);
	matchMedia("(prefers-color-scheme: dark)").addEventListener("change", colorBars);
})();
