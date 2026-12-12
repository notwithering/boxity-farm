package website

import (
	"cmp"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"main/farm"
	"net/http"
	"slices"
	"strings"
	"sync"
)

//go:embed static
var staticFiles embed.FS

type Handler struct {
	mutex   sync.Mutex
	manager *farm.Manager
	errors  []error
	mux     *http.ServeMux
}

func NewHandler(manager *farm.Manager) *Handler {
	h := &Handler{manager: manager, mux: http.NewServeMux()}

	root, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	h.mux.Handle("GET /", http.FileServerFS(root))

	h.mux.HandleFunc("GET /api/state", h.state)
	h.mux.HandleFunc("GET /api/workers/export", h.export)

	h.mux.HandleFunc("POST /api/errors/clear", h.action(h.clearErrors))
	h.mux.HandleFunc("POST /api/workers", h.action(h.newWorkers))
	h.mux.HandleFunc("POST /api/workers/import", h.action(h.importWorkers))
	h.mux.HandleFunc("POST /api/workers/update", h.action(h.update))
	h.mux.HandleFunc("POST /api/workers/remove", h.action(h.remove))
	h.mux.HandleFunc("POST /api/workers/reauth", h.action(h.reauth))
	h.mux.HandleFunc("POST /api/farm/ad/start", h.action(h.startAdFarm))
	h.mux.HandleFunc("POST /api/farm/mission/start", h.action(h.startMissionFarm))
	h.mux.HandleFunc("POST /api/transfer", h.action(h.transfer))

	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) error(e error) {
	h.mutex.Lock()
	h.errors = append(h.errors, e)
	h.mutex.Unlock()
}

func (h *Handler) errorStrings() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	out := make([]string, len(h.errors))
	for i, e := range h.errors {
		out[i] = e.Error()
	}
	return out
}

func (h *Handler) clearErrors(request) {
	h.mutex.Lock()
	h.errors = nil
	h.mutex.Unlock()
}

type workerJSON struct {
	ID                int    `json:"id"`
	LoggedIn          bool   `json:"loggedIn"`
	Username          string `json:"username"`
	Image             string `json:"image"`
	Bux               int    `json:"bux"`
	AdFarmStatus      uint8  `json:"adFarmStatus"`
	MissionFarmStatus uint8  `json:"missionFarmStatus"`
}

type stateJSON struct {
	Errors   []string     `json:"errors"`
	Workers  []workerJSON `json:"workers"`
	TotalBux int          `json:"totalBux"`
}

func (h *Handler) state(w http.ResponseWriter, r *http.Request) {
	state := stateJSON{
		Workers: []workerJSON{},
	}

	h.mutex.Lock()

	state.Errors = make([]string, len(h.errors))
	for i, err := range h.errors {
		state.Errors[i] = err.Error()
	}

	h.errors = nil
	h.mutex.Unlock()

	for worker := range h.manager.Workers() {
		user := worker.User()
		data := user.Data()

		image := data.ProfilePicture
		if image != "" && !strings.Contains(image, "://") {
			image = "https://static.bloxity.io/img" + image
		}

		state.Workers = append(state.Workers, workerJSON{
			ID:                worker.ID,
			LoggedIn:          user.LoggedIn(),
			Username:          data.Username,
			Image:             image,
			Bux:               data.Bux,
			AdFarmStatus:      worker.AdFarmStatus(),
			MissionFarmStatus: worker.MissionFarmStatus(),
		})
		state.TotalBux += data.Bux
	}

	slices.SortFunc(state.Workers, func(a, b workerJSON) int {
		return cmp.Compare(a.ID, b.ID)
	})

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(state); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", "no-store")
	for worker := range h.manager.Workers() {
		fmt.Fprintln(w, worker.User().Context().Session)
	}
}

type request struct {
	Workers   []int    `json:"workers"`
	Amount    int      `json:"amount"`
	Recipient string   `json:"recipient"`
	Sessions  []string `json:"sessions"`
}

func (h *Handler) action(fn func(request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
			return
		}

		var req request
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			h.error(fmt.Errorf("bad request: %w", err))
		} else {
			fn(req)
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) selectedWorkers(req request) []*farm.Worker {
	var workers []*farm.Worker
	for _, id := range req.Workers {
		if worker, ok := h.manager.GetWorker(id); ok {
			workers = append(workers, worker)
		}
	}
	if len(workers) == 0 {
		h.error(errors.New("select at least one worker"))
	}
	return workers
}

func (h *Handler) newWorkers(req request) {
	amount := min(max(req.Amount, 1), 99)

	for range amount {
		w := h.manager.NewWorker()
		if err := w.User().Login(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) importWorkers(req request) {
	for _, session := range req.Sessions {
		worker := h.manager.NewWorker()
		user := worker.User()

		user.SetSession(session)
		if err := user.Login(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) startAdFarm(req request) {
	for _, worker := range h.selectedWorkers(req) {
		go func() {
			if err := h.manager.AdFarm(worker); err != nil {
				h.error(err)
			}
		}()
	}
}

func (h *Handler) startMissionFarm(req request) {
	for _, worker := range h.selectedWorkers(req) {
		go func() {
			if err := h.manager.MissionFarm(worker); err != nil {
				h.error(err)
			}
		}()
	}
}

func (h *Handler) transfer(req request) {
	recipient := strings.ToLower(strings.TrimSpace(req.Recipient))
	if recipient == "" {
		h.error(errors.New("enter a recipient"))
		return
	}
	if req.Amount <= 1 {
		h.error(errors.New("transfer amount <= 0"))
		return
	}

	sources := h.selectedWorkers(req)

	var dst *farm.Worker
	for worker := range h.manager.Workers() {
		if strings.ToLower(worker.User().Data().Username) == recipient {
			dst = worker
			break
		}
	}

	for _, src := range sources {
		if strings.ToLower(src.User().Data().Username) == recipient {
			continue
		}

		if dst != nil {
			if err := h.manager.Transfer(src.ID, dst.ID, req.Amount); err != nil {
				h.error(err)
			}
			continue
		}

		amount := min(req.Amount, src.User().Data().Bux)
		if amount <= 0 {
			continue
		}

		if _, err := src.User().SendBux(recipient, amount); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) update(req request) {
	for _, worker := range h.selectedWorkers(req) {
		if err := worker.User().Update(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) remove(req request) {
	for _, worker := range h.selectedWorkers(req) {
		h.manager.RemoveWorker(worker.ID)
	}
}

func (h *Handler) reauth(req request) {
	for _, worker := range h.selectedWorkers(req) {
		if err := worker.User().Login(); err != nil {
			h.error(err)
		}
	}
}
