(() => {
	const STORAGE_KEY = "alice-theme";
	const COLORS = { light: "#f7fbfe", dark: "#0c1622" };
	const root = document.documentElement;
	const media = window.matchMedia("(prefers-color-scheme: dark)");
	const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

	function readStored() {
		try {
			const value = window.localStorage.getItem(STORAGE_KEY);
			return value === "light" || value === "dark" ? value : null;
		} catch {
			return null;
		}
	}

	function store(theme) {
		try {
			window.localStorage.setItem(STORAGE_KEY, theme);
		} catch {
			// Storage unavailable (private mode, etc.) — theme still applies for this page.
		}
	}

	function resolveTheme() {
		return readStored() || (media.matches ? "dark" : "light");
	}

	function applyTheme(theme) {
		root.dataset.theme = theme;
		const meta = document.querySelector('meta[name="theme-color"]');
		if (meta) meta.setAttribute("content", COLORS[theme]);
		const toggle = document.querySelector("[data-theme-toggle]");
		if (toggle) {
			const next = theme === "dark" ? "Activar modo claro" : "Activar modo oscuro";
			toggle.setAttribute("aria-label", next);
			toggle.setAttribute("title", next);
		}
	}

	function canAnimate() {
		return typeof document.startViewTransition === "function" && !reducedMotion.matches;
	}

	function switchWithReveal(update, origin) {
		if (!canAnimate()) {
			update();
			return;
		}

		const rect = origin.getBoundingClientRect();
		const x = rect.left + rect.width / 2;
		const y = rect.top + rect.height / 2;
		const radius = Math.hypot(
			Math.max(x, window.innerWidth - x),
			Math.max(y, window.innerHeight - y)
		);

		root.classList.add("is-theme-reveal");
		const transition = document.startViewTransition(update);
		transition.ready
			.then(() => {
				root.animate(
					{
						clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`],
					},
					{
						duration: 420,
						easing: "cubic-bezier(0.22, 1, 0.36, 1)",
						pseudoElement: "::view-transition-new(root)",
					}
				);
			})
			.catch(() => {});
		transition.finished.finally(() => root.classList.remove("is-theme-reveal"));
	}

	function switchWithCrossFade(update) {
		if (!canAnimate()) {
			update();
			return;
		}
		document.startViewTransition(update);
	}

	applyTheme(resolveTheme());

	document.addEventListener("DOMContentLoaded", () => {
		applyTheme(resolveTheme());
		const toggle = document.querySelector("[data-theme-toggle]");
		if (toggle) {
			toggle.addEventListener("click", () => {
				const next = root.dataset.theme === "dark" ? "light" : "dark";
				store(next);
				switchWithReveal(() => applyTheme(next), toggle);
			});
		}
	});

	media.addEventListener("change", () => {
		if (!readStored()) {
			switchWithCrossFade(() => applyTheme(resolveTheme()));
		}
	});
})();
