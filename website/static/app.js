function main() {
	renderErrors();
	refresh();
	addListeners();
	setInterval(refresh, 1000);
}

let workers = [];
let totalBux = 0;
let selected = new Set();
let lastKey = "";

async function refresh() {
	try {
		const resp = await fetch("/api/state");
		const state = await resp.json();

		workers = state.workers;
		totalBux = state.totalBux;

		if (state.errors.length) {
			errors.push(...state.errors);
			renderErrors();
		}

		const ids = new Set(workers.map((w) => w.id));
		selected = new Set([...selected].filter((id) => ids.has(id)));

		const key = JSON.stringify([workers, totalBux]);
		if (key !== lastKey) {
			lastKey = key;
			renderWorkers();
		}
	} catch {}
}

let errors = [];

function renderErrors() {
	document.getElementById("errors").hidden = !errors.length;
	const list = document.getElementById("error-list");
	list.replaceChildren(
		...errors.map((err) => {
			const li = document.createElement("li");
			li.textContent = err;
			return li;
		}),
	);
}

function renderWorkers() {
	document.getElementById("no-workers").hidden = !!workers.length;
	document.getElementById("workers-table").hidden = !workers.length;
	document.getElementById("worker-count").textContent = workers.length;
	document.getElementById("total-bux").textContent = totalBux;

	const rows = workers.map((w) => {
		const tr = document.createElement("tr");

		const checkTd = document.createElement("td");
		const check = document.createElement("input");
		check.type = "checkbox";
		check.value = w.id;
		check.checked = selected.has(w.id);
		check.setAttribute("aria-label", "select " + w.username);
		checkTd.append(check);
		tr.append(checkTd);

		if (w.loggedIn) {
			const imgTd = document.createElement("td");
			const img = document.createElement("img");
			img.height = 24;
			img.src = w.image;
			img.alt = "";
			imgTd.append(img);

			tr.append(
				imgTd,
				cell(w.username),
				cell(w.bux),
				cell(adStatus(w.adFarmStatus)),
				cell(missionStatus(w.missionFarmStatus)),
			);
		} else {
			const td = cell("not logged in");
			td.colSpan = 5;
			td.align = "center";
			tr.append(td);
		}

		return tr;
	});

	document.getElementById("workers-body").replaceChildren(...rows);
	renderSelectAll();
}

function cell(text) {
	const td = document.createElement("td");
	td.textContent = text;
	return td;
}

const adStatus = (s) =>
	({
		0: "idle",
		1: "watching ad",
		2: "waiting for ad",
	})[s] ?? "unknown";

const missionStatus = (s) =>
	({
		0: "not running",
		1: "running",
	})[s] ?? "unknown";

function renderSelectAll() {
	document.getElementById("select-all").checked = workers.length > 0 && selected.size === workers.length;
}

async function act(path, body) {
	try {
		const resp = await fetch(path, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(body),
		});

		if (!resp.ok) {
			const { error } = await resp.json().catch(() => ({}));
			errors.push(error || `request failed (${resp.status})`);
			renderErrors();
		}
	} catch {
		errors.push("could not reach server");
		renderErrors();
	}
	await refresh();
}

async function actWithWorkers(path, extra = {}) {
	await act(path, { workers: [...selected], ...extra });
}

function addListeners() {
	document.getElementById("clear-errors").addEventListener("click", () => {
		errors = [];
		renderErrors();
	});

	document.getElementById("select-all").addEventListener("change", (e) => {
		selected = new Set(e.target.checked ? workers.map((w) => w.id) : []);
		renderWorkers();
	});

	document.getElementById("workers-body").addEventListener("change", (e) => {
		if (e.target.type !== "checkbox") return;
		const id = Number(e.target.value);
		if (e.target.checked) selected.add(id);
		else selected.delete(id);
		renderSelectAll();
	});

	document.getElementById("add-workers-form").addEventListener("submit", (e) => {
		e.preventDefault();
		act("/api/workers", { amount: Number(document.getElementById("add-amount").value) });
	});

	document.getElementById("remove-workers").addEventListener("click", () => actWithWorkers("/api/workers/remove"));

	document.getElementById("import-workers-form").addEventListener("submit", async (e) => {
		e.preventDefault();

		const file = document.getElementById("sessions-file").files[0];
		if (!file) return;

		const text = await file.text();
		const lines = text
			.split(/\r?\n/)
			.map((line) => line.trim())
			.filter((line) => line !== "");

		act("/api/workers/import", { sessions: lines });
	});

	document.getElementById("start-ad-farm").addEventListener("click", () => {
		actWithWorkers("/api/farm/ad/start");
	});

	document
		.getElementById("start-mission-farm")
		.addEventListener("click", () => actWithWorkers("/api/farm/mission/start"));

	document.getElementById("transfer-form").addEventListener("submit", (e) => {
		e.preventDefault();
		actWithWorkers("/api/transfer", {
			amount: Number(document.getElementById("transfer-amount").value),
			recipient: document.getElementById("transfer-recipient").value,
		});
	});

	document.getElementById("update-workers").addEventListener("click", () => actWithWorkers("/api/workers/update"));
	document.getElementById("reauth-workers").addEventListener("click", () => actWithWorkers("/api/workers/reauth"));
}

main();
