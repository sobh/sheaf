// Added by "sheaf serve" only: reload the page when it has changed. A hidden
// tab does not listen, as a browser allows few connections to one server; it
// catches up when it is shown.
(() => {
	const version = "VERSION";
	let source, retry;

	function listen() {
		clearTimeout(retry);
		source?.close();
		if (document.hidden) return;
		source = new EventSource("/.sheaf/changes?page=" + encodeURIComponent(location.pathname));
		source.onmessage = (event) => {
			if (event.data !== version) location.reload();
		};
		// The server is stopped or starting again
		source.onerror = () => {
			source.close();
			retry = setTimeout(listen, 1000);
		};
	}

	document.addEventListener("visibilitychange", listen);
	addEventListener("pageshow", listen);
})();
