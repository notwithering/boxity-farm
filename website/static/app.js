function app() {
	return {
		loaded: false,
		workers: [],
		totalBux: 0,
		errors: [],
		selected: [],
		addAmount: 1,
		transfer: { amount: null, recipient: "" },

		adStatus: (s) =>
			({
				0: "idle",
				1: "watching ad",
				2: "waiting for ad",
			})[s] ?? "unknown",

		missionStatus: (s) =>
			({
				0: "not running",
				1: "running",
			})[s] ?? "unknown",

		start() {
			this.refresh();
			setInterval(() => this.refresh(), 1000);
		},

		async refresh() {
			try {
				const resp = await fetch("/api/state");
				const state = await resp.json();
				this.workers = state.workers;
				this.totalBux = state.totalBux;
				this.errors.push(...state.errors);
				this.loaded = true;

				const ids = new Set(state.workers.map((w) => String(w.id)));
				const kept = this.selected.filter((id) => ids.has(String(id)));
				if (kept.length !== this.selected.length) this.selected = kept;
			} catch {}
		},

		actWithWorkers(path, extra = {}) {
			return this.act(path, {
				workers: this.selected.map(Number),
				...extra,
			});
		},

		async act(path, body) {
			try {
				const resp = await fetch(path, {
					method: "POST",
					headers: { "Content-Type": "application/json" },
					body: JSON.stringify(body),
				});

				if (!resp.ok) {
					const { error } = await resp.json().catch(() => ({}));
					this.errors.push(error || `request failed (${resp.status})`);
				}
			} catch {
				this.errors.push("could not reach server");
			}
			await this.refresh();
		},
	};
}
