(() => {
	const header = document.querySelector(".site-header");
	if (!header) return;

	const threshold = 8;
	let lastY = Math.max(window.scrollY, 0);
	let direction = 0;
	let distance = 0;
	let ticking = false;

	function setHidden(hidden) {
		header.classList.toggle("is-hidden", hidden);
	}

	function show() {
		setHidden(false);
		direction = 0;
		distance = 0;
	}

	function update() {
		ticking = false;
		const y = Math.max(window.scrollY, 0);

		if (y <= 8) {
			lastY = y;
			show();
			return;
		}

		const delta = y - lastY;
		lastY = y;
		if (delta === 0) return;

		const nextDirection = delta > 0 ? 1 : -1;
		if (nextDirection !== direction) {
			direction = nextDirection;
			distance = 0;
		}
		distance += Math.abs(delta);
		if (distance < threshold) return;

		setHidden(direction > 0);
		distance = 0;
	}

	function onScroll() {
		if (ticking) return;
		ticking = true;
		requestAnimationFrame(update);
	}

	window.addEventListener("scroll", onScroll, { passive: true });
	window.addEventListener("resize", onScroll, { passive: true });
	header.addEventListener("focusin", show);
})();
