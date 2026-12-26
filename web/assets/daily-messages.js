(() => {
	const card = document.querySelector("[data-daily-messages]");
	if (!card) return;

	const messages = Array.from(card.querySelectorAll("[data-daily-message]"));
	if (messages.length === 0) return;

	const baseDay = Number(card.dataset.day);
	const baseIndex = Number(card.dataset.index);
	let shownIndex = baseIndex;

	const formatter = new Intl.DateTimeFormat("en-US", {
		timeZone: "America/Santiago",
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
	});

	function santiagoDay(now) {
		const parts = {};
		for (const part of formatter.formatToParts(now)) {
			if (part.type !== "literal") parts[part.type] = part.value;
		}
		return Math.floor(
			Date.UTC(Number(parts.year), Number(parts.month) - 1, Number(parts.day)) / 86400000
		);
	}

	function update() {
		const offset = santiagoDay(new Date()) - baseDay;
		const index = (((baseIndex + offset) % messages.length) + messages.length) % messages.length;
		if (index === shownIndex) return;

		shownIndex = index;
		messages.forEach((message, i) => {
			message.hidden = i !== index;
		});
	}

	setInterval(update, 30000);
	document.addEventListener("visibilitychange", () => {
		if (!document.hidden) update();
	});
})();
