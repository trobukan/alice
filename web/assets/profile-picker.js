(() => {
	const card = document.querySelector("[data-profile-card]");
	if (!card) return;

	const picker = card.querySelector("[data-profile-picker]");
	const nameEl = card.querySelector("[data-profile-name]");
	const flagEl = card.querySelector("[data-profile-flag]");
	const sparkleEl = card.querySelector(".sparkle");
	if (!picker || !nameEl) return;

	const buttons = Array.from(picker.querySelectorAll(".picker-card"));
	const likesLists = Array.from(card.querySelectorAll("[data-profile-likes]"));
	const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
	let animating = false;

	function setActive(target) {
		const activeIndex = buttons.indexOf(target);
		for (const button of buttons) {
			const selected = button === target;
			button.classList.toggle("is-selected", selected);
			button.setAttribute("aria-pressed", String(selected));
		}
		likesLists.forEach((list, index) => {
			list.hidden = index !== activeIndex;
		});
	}

	function applyProfile(name, flag) {
		nameEl.textContent = name;
		if (flagEl && flag) flagEl.setAttribute("src", flag);
		card.setAttribute("aria-label", name);
	}

	function setName(name, flag, animate) {
		const sameName = nameEl.textContent === name;
		const sameFlag = !flagEl || !flag || flagEl.getAttribute("src") === flag;
		if (sameName && sameFlag) return;

		if (!animate || reduceMotion.matches || typeof nameEl.animate !== "function") {
			applyProfile(name, flag);
			return;
		}

		const out = nameEl.animate(
			[
				{ opacity: 1, transform: "translateY(0)" },
				{ opacity: 0, transform: "translateY(5px)" }
			],
			{ duration: 120, easing: "ease-in", fill: "forwards" }
		);
		out.onfinish = () => {
			applyProfile(name, flag);
			out.cancel();
			nameEl.animate(
				[
					{ opacity: 0, transform: "translateY(-5px)" },
					{ opacity: 1, transform: "translateY(0)" }
				],
				{ duration: 220, easing: "cubic-bezier(0.22, 1, 0.36, 1)" }
			);
		};
	}

	function twinkle() {
		if (!sparkleEl || reduceMotion.matches || typeof sparkleEl.animate !== "function") return;

		sparkleEl.animate(
			[
				{ transform: "rotate(0deg) scale(1)", opacity: 1 },
				{ transform: "rotate(90deg) scale(1.25)", opacity: 0.7, offset: 0.5 },
				{ transform: "rotate(180deg) scale(1)", opacity: 1 }
			],
			{ duration: 300, easing: "cubic-bezier(0.22, 1, 0.36, 1)" }
		);
	}

	function select(target) {
		if (animating || target.classList.contains("is-selected")) return;

		const current = buttons.find((button) => button.classList.contains("is-selected"));
		if (!current) return;

		setActive(target);
		twinkle();
		const nextName = target.dataset.name || "";
		const nextFlag = target.dataset.flag || "";

		if (reduceMotion.matches || typeof target.animate !== "function") {
			setName(nextName, nextFlag, false);
			return;
		}

		animating = true;
		setName(nextName, nextFlag, true);

		const size = target.offsetWidth;
		const step = picker.clientWidth - size;

		target.style.zIndex = "3";
		current.style.zIndex = "1";

		const over = target.animate(
			[
				{ transform: `translateX(${step}px) scale(0.84)`, opacity: 0.6 },
				{
					transform: `translateX(${step * 0.5}px) translateY(-20px) scale(0.94) rotate(-3deg)`,
					opacity: 0.86,
					offset: 0.5
				},
				{ transform: "translateX(0) translateY(0) scale(1) rotate(0deg)", opacity: 1 }
			],
			{ duration: 560, easing: "cubic-bezier(0.22, 1, 0.36, 1)" }
		);

		current.animate(
			[
				{ transform: "translateX(0) translateY(0) scale(1) rotate(0deg)", opacity: 1 },
				{
					transform: `translateX(${step * 0.5}px) translateY(18px) scale(0.92) rotate(3deg)`,
					opacity: 0.85,
					offset: 0.5
				},
				{ transform: `translateX(${step}px) translateY(0) scale(0.84) rotate(0deg)`, opacity: 0.6 }
			],
			{ duration: 560, easing: "cubic-bezier(0.22, 1, 0.36, 1)" }
		);

		over.onfinish = () => {
			animating = false;
			target.style.zIndex = "";
			current.style.zIndex = "";
		};
	}

	for (const button of buttons) {
		button.addEventListener("click", () => select(button));
	}
})();
