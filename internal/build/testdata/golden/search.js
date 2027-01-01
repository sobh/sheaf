// search.js: sheaf's own search. The page has its button, which this shows. The
// text of the site, search-index.js, is fetched when the search first opens.

// The places where all words of query are, the best first. index is a list of
// pages: u is the URL, t the title, g the tags, and s the sections, each with its ID, its
// heading, and its text. A snippet is a list of texts; the ones to mark say so.
// A word that is nowhere stands for the words of the site that are most like it,
// and similar on the results then says so.
const findInSheaf = (() => {
	// Letters as they are compared: without capitals, accents, and Arabic vowel
	// signs, and with one form of alef, yeh, and heh. places gets the place in
	// text of each character.
	const same = { "ى": "ي", "ة": "ه", "ـ": "" };
	const plain = (c) => same[c] ?? c.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
	const fold = (text, places) => {
		if (!places) return text.toLowerCase().replace(/[^\0-\x7f]/gu, plain);
		let folded = "", at = 0;
		for (const c of text) {
			for (const p of plain(c)) {
				folded += p;
				for (let i = 0; i < p.length; i++) places.push(at);
			}
			at += c.length;
		}
		places.push(at);
		return folded;
	};

	const isLetter = /[\p{L}\p{N}]/u;
	const startOfWord = (text, word) => {
		for (let i = text.indexOf(word); i >= 0; i = text.indexOf(word, i + 1)) {
			if (i === 0 || !isLetter.test(text[i - 1]) || !isLetter.test(word[0])) return i;
		}
		return -1;
	};
	// The start of a word counts for more than the middle of one
	const score = (text, word, points) => {
		if (!text.includes(word)) return 0;
		return startOfWord(text, word) >= 0 ? points : points / 3;
	};

	const LENGTH = 160;
	const snippet = (text, words) => {
		const places = [];
		const folded = fold(text, places);
		const found = [];
		for (const word of words) {
			for (let i = folded.indexOf(word); i >= 0; i = folded.indexOf(word, i + word.length)) {
				// To the next letter, so that the signs on the last one are in it
				found.push([places[i], places[i + word.length]]);
			}
		}
		found.sort((a, b) => a[0] - b[0] || b[1] - a[1]);

		let start = Math.max(0, (found[0]?.[0] ?? 0) - LENGTH / 4);
		if (start > 0) start = text.indexOf(" ", start) + 1 || start;
		if (found.length) start = Math.min(start, found[0][0]);
		let end = Math.min(text.length, start + LENGTH);
		if (end < text.length) end = Math.max(text.lastIndexOf(" ", end), start + LENGTH / 2);

		const parts = [];
		const add = (from, to, mark) => {
			if (to > from) parts.push({ text: text.slice(from, to), mark });
		};
		let at = start;
		if (start > 0) parts.push({ text: "… ", mark: false });
		for (const [from, to] of found) {
			if (from < at || from >= end) continue;
			add(at, from, false);
			add(from, to, true);
			at = to;
		}
		add(at, end, false);
		if (end < text.length) parts.push({ text: " …", mark: false });
		return parts;
	};

	// How many letters are missing, added, wrong, or swapped with the next one
	// between typed and word, or the start of word, as the reader may still be
	// typing: that counts half a mistake more. Infinity when there are over most.
	const mistakes = (typed, word, most) => {
		const end = Math.min(word.length, typed.length + most);
		let before, last = [], row = Array.from({ length: end + 1 }, (_, j) => j);
		for (let i = 1; i <= typed.length; i++) {
			[before, last, row] = [last, row, [i]];
			let least = i;
			for (let j = 1; j <= end; j++) {
				const same = typed[i - 1] === word[j - 1];
				row[j] = Math.min(last[j] + 1, row[j - 1] + 1, last[j - 1] + (same ? 0 : 1));
				if (i > 1 && j > 1 && typed[i - 1] === word[j - 2] && typed[i - 2] === word[j - 1]) {
					row[j] = Math.min(row[j], before[j - 2] + 1);
				}
				least = Math.min(least, row[j]);
			}
			if (least > most) return Infinity;
		}
		const whole = end === word.length ? row[end] : Infinity;
		const start = Math.min(...row);
		return Math.min(whole <= most ? whole : Infinity, start <= most ? start + .5 : Infinity);
	};

	// The words of the site that are most like typed; none for a short one, which
	// is like too many
	let known, knownIndex;
	const similarTo = (index, typed) => {
		const most = typed.length < 4 ? 0 : typed.length < 8 ? 1 : 2;
		if (!most) return [];
		if (knownIndex !== index) {
			known = new Set();
			for (const { folded } of index) {
				for (const text of [folded.title, folded.tags, ...folded.sections.flat()]) {
					for (const word of text.split(/[^\p{L}\p{N}]+/u)) if (word.length > 2) known.add(word);
				}
			}
			knownIndex = index;
		}
		let least = Infinity, found = [];
		for (const word of known) {
			const n = mistakes(typed, word, most);
			if (n < least) [least, found] = [n, []];
			if (n === least && n < Infinity) found.push(word);
		}
		return found;
	};

	const isIn = ({ folded }, word) => folded.title.includes(word) || folded.tags.includes(word)
		|| folded.sections.some(([heading, text]) => heading.includes(word) || text.includes(word));

	return (index, query) => {
		const typed = [...new Set(fold(query).split(/\s+/).filter(Boolean))];
		for (const page of typed.length ? index : []) {
			page.folded ??= { title: fold(page.t), tags: fold((page.g ?? []).map((tag) => "#" + tag).join(" ")), sections: page.s.map(([, h, text]) => [fold(h), fold(text)]) };
		}
		const similar = new Set(typed.filter((word) => !index.some((page) => isIn(page, word))));
		const words = typed.map((word) => similar.has(word) ? similarTo(index, word) : [word]);
		const results = typed.length && words.every((forms) => forms.length) ? find(index, words) : [];
		results.similar = similar.size > 0;
		return results;
	};

	// words has a list for each word: what can stand for it
	function find(index, words) {
		const phrase = words.map(([word]) => word).join(" ");
		const best = (text, forms, points) => Math.max(...forms.map((word) => score(text, word, points)));
		const results = [];
		for (const page of index) {
			const { title, tags, sections } = page.folded;
			sections.forEach(([heading, text], i) => {
				let points = 0, here = i === 0;
				for (const forms of words) {
					const own = best(heading, forms, 12) + best(text, forms, 3);
					const all = own + best(title, forms, i === 0 ? 30 : 1) + best(tags, forms, i === 0 ? 15 : 1);
					if (!all) return;
					here ||= own > 0; // not every section of a page by its title or tags
					points += all;
				}
				if (!here) return;
				if (i === 0 && title === phrase) points += 50;
				if (heading === phrase) points += 20;
				if (words.length > 1 && text.includes(phrase)) points += 5;
				results.push({ page, i, points });
			});
		}
		results.sort((a, b) => b.points - a.points); // else in the order of the site
		return results.map(({ page, i }) => {
			const [id, heading, text] = page.s[i];
			return {
				// In a site in one file, a page is itself a place to jump to
				url: page.u + (id && (page.u.startsWith("#") ? ":" : "#") + encodeURIComponent(id)),
				title: page.t,
				heading,
				tags: (page.g ?? []).filter((tag) => words.flat().some((word) => fold("#" + tag).includes(word))),
				get snippet() { return snippet(text, words.flat()); },
			};
		});
	}
})();

(() => {
	const button = document.querySelector(".open-search");
	if (!button) return;
	// The theme's texts in the site's language; words.js has them, if it is not
	// English. The names in braces are filled in.
	const word = (text, holes = {}) => (globalThis.sheafWords?.[text] ?? text)
		.replace(/\{(\w+)\}/g, (hole, name) => holes[name] ?? hole);
	const root = button.dataset.root;
	const MOST = 50; // results on the screen

	let dialog, input, list, message;
	const element = (name, className, text = "") => {
		const made = document.createElement(name);
		made.className = className;
		made.textContent = text;
		return made;
	};

	const show = () => {
		if (typeof sheafIndex === "undefined") return; // not here yet
		const results = findInSheaf(sheafIndex, input.value);
		list.replaceChildren(...results.slice(0, MOST).map((result) => {
			const item = document.createElement("li");
			const link = document.createElement("a");
			link.href = result.url.startsWith("#") ? result.url : root + result.url;
			link.append(element("span", "search-page", result.title));
			if (result.heading) link.append(element("span", "search-heading", result.heading));
			for (const tag of result.tags) link.append(element("span", "search-tag", "#" + tag));
			const text = element("span", "search-text");
			text.dir = "auto";
			for (const part of result.snippet) {
				text.append(part.mark ? element("mark", "", part.text) : part.text);
			}
			link.append(text);
			item.append(link);
			return item;
		}));
		const n = results.length;
		const found = n > MOST ? word("The best {most} of {n} results", { most: MOST, n })
			: n === 1 ? word("1 result") : word("{n} results", { n });
		message.textContent = !input.value.trim() ? "" : !n ? word("Nothing found")
			: results.similar ? word("{results} for similar words", { results: found }) : found;
	};

	const load = () => {
		const script = document.createElement("script");
		script.src = button.dataset.index ?? root + "search-index.js"; // each language has its own
		script.onload = show;
		script.onerror = () => {
			script.remove();
			message.textContent = word("The search could not be loaded");
		};
		document.head.append(script);
	};

	const make = () => {
		dialog = element("dialog", "search-dialog");
		dialog.setAttribute("aria-label", word("Search"));
		input = element("input", "search-input");
		input.type = "search";
		input.dir = "auto"; // Arabic from the right
		input.placeholder = word("Search");
		input.setAttribute("aria-label", word("Search"));
		input.autocomplete = "off";
		input.spellcheck = false;
		message = element("p", "search-message");
		message.setAttribute("role", "status");
		list = element("ul", "search-results");
		dialog.append(input, message, list);
		document.body.append(dialog);

		input.addEventListener("input", show);
		dialog.addEventListener("click", (event) => {
			// Beside the box, or a result, which may be on this page
			if (event.target === dialog || event.target.closest("a")) dialog.close();
		});
		// Up and down go through the results, and Enter in the box takes the first
		dialog.addEventListener("keydown", (event) => {
			if (event.isComposing) return;
			const links = [...list.querySelectorAll("a")];
			const now = links.indexOf(document.activeElement);
			if (event.key === "Escape") {
				dialog.close(); // the browser would first empty the box
			} else if (event.key === "Enter" && document.activeElement === input) {
				links[0]?.click();
			} else if (event.key === "ArrowDown") {
				links[Math.min(now + 1, links.length - 1)]?.focus();
			} else if (event.key === "ArrowUp") {
				if (now < 0) return;
				(links[now - 1] ?? input).focus();
			} else {
				return;
			}
			event.preventDefault();
		});
	};

	const open = () => {
		if (!dialog) make();
		if (typeof sheafIndex === "undefined") load();
		dialog.showModal();
		input.select();
	};
	button.addEventListener("click", open);
	button.hidden = false;

	// "/", and Ctrl+K or Cmd+K, also on a keyboard with other letters than these
	document.addEventListener("keydown", (event) => {
		const { key, code, target } = event;
		const k = /^[a-z]$/i.test(key) ? key.toLowerCase() === "k" : code === "KeyK";
		const withK = k && (event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey;
		const slash = key === "/" && !event.ctrlKey && !event.metaKey && !event.altKey
			&& !target.closest?.("input, textarea, select, [contenteditable]");
		if (!withK && !slash || document.querySelector("dialog[open]")) return;
		event.preventDefault();
		open();
	});
})();
