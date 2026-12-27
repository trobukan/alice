(() => {
	const root = document.querySelector("[data-age]");
	if (!root) return;

	const spanEl = root.querySelector("[data-age-span]");
	const clockEl = root.querySelector("[data-age-clock]");
	if (!spanEl || !clockEl) return;

	const since = Number(root.dataset.since);
	if (!Number.isFinite(since)) return;

	const timeZone = root.dataset.timezone || "America/Santiago";
	const formatter = new Intl.DateTimeFormat("en-CA", {
		timeZone,
		year: "numeric",
		month: "2-digit",
		day: "2-digit",
		hour: "2-digit",
		minute: "2-digit",
		second: "2-digit",
		hourCycle: "h23",
	});

	function localParts(date) {
		const parts = {};
		for (const part of formatter.formatToParts(date)) {
			if (part.type !== "literal") parts[part.type] = part.value;
		}
		return {
			year: Number(parts.year),
			month: Number(parts.month),
			day: Number(parts.day),
			hour: Number(parts.hour),
			minute: Number(parts.minute),
			second: Number(parts.second),
		};
	}

	function plural(n, one, many) {
		return `${n} ${n === 1 ? one : many}`;
	}

	function spanText(start, now) {
		const startDate = Date.UTC(start.year, start.month - 1, start.day);
		const nowDate = Date.UTC(now.year, now.month - 1, now.day);
		if (nowDate < startDate) return "0 días";

		let years = now.year - start.year;
		let months = now.month - start.month;
		if (now.day < start.day) months--;
		if (months < 0) {
			years--;
			months += 12;
		}

		const anchor = Date.UTC(start.year + years, start.month - 1 + months, start.day);
		const days = Math.round((nowDate - anchor) / 86400000);

		const parts = [];
		if (years > 0) parts.push(plural(years, "año", "años"));
		if (months > 0) parts.push(plural(months, "mes", "meses"));
		if (days > 0 || parts.length === 0) parts.push(plural(days, "día", "días"));
		if (parts.length === 1) return parts[0];
		return parts.slice(0, -1).join(", ") + " y " + parts[parts.length - 1];
	}

	function pad(n) {
		return String(n).padStart(2, "0");
	}

	function clockText(start, now) {
		const startDate = Date.UTC(start.year, start.month - 1, start.day);
		const nowDate = Date.UTC(now.year, now.month - 1, now.day);
		if (nowDate < startDate) return "00:00:00";
		return `${pad(now.hour)}:${pad(now.minute)}:${pad(now.second)}`;
	}

	const start = localParts(new Date(since));
	let shownSpan = spanEl.textContent;
	let shownClock = clockEl.textContent;

	function update() {
		const now = localParts(new Date());
		const span = spanText(start, now);
		const clock = clockText(start, now);

		if (span !== shownSpan) {
			spanEl.textContent = span;
			shownSpan = span;
		}
		if (clock !== shownClock) {
			clockEl.textContent = clock;
			shownClock = clock;
		}
	}

	update();
	setInterval(update, 1000);
	document.addEventListener("visibilitychange", () => {
		if (!document.hidden) update();
	});
})();
