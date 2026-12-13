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

	h.mux.HandleFunc("GET /api/state", h.getState)
	h.mux.HandleFunc("GET /api/workers/export", h.exportWorkers)

	h.mux.HandleFunc("POST /api/workers", h.newWorkers)
	h.mux.HandleFunc("POST /api/workers/import", h.importWorkers)
	h.mux.HandleFunc("POST /api/workers/update", h.updateWorkers)
	h.mux.HandleFunc("POST /api/workers/remove", h.removeWorkers)
	h.mux.HandleFunc("POST /api/workers/reauth", h.reauthWorkers)
	h.mux.HandleFunc("POST /api/farm/ad/start", h.startAdFarm)
	h.mux.HandleFunc("POST /api/farm/mission/start", h.startMissionFarm)
	h.mux.HandleFunc("POST /api/transfer", h.transfer)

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

func (h *Handler) getState(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) exportWorkers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", "no-store")
	for worker := range h.manager.Workers() {
		fmt.Fprintln(w, worker.User().Context().Session)
	}
}

func (h *Handler) asJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var zero T

	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return zero, false
	}

	var req T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.error(fmt.Errorf("bad request: %w", err))
		return zero, false
	}

	return req, true
}

func (h *Handler) toWorkers(workerIds []int) []*farm.Worker {
	var workers []*farm.Worker
	for _, id := range workerIds {
		if worker, ok := h.manager.GetWorker(id); ok {
			workers = append(workers, worker)
		}
	}
	if len(workers) == 0 {
		h.error(errors.New("select at least one worker"))
	}
	return workers
}

func (h *Handler) newWorkers(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Amount int `json:"amount"`
	}](w, r)
	if !ok {
		return
	}

	amount := min(max(data.Amount, 1), 99)

	for range amount {
		w := h.manager.NewWorker()
		if err := w.User().Login(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) importWorkers(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Sessions []string `json:"sessions"`
	}](w, r)
	if !ok {
		return
	}

	for _, session := range data.Sessions {
		worker := h.manager.NewWorker()
		user := worker.User()

		user.SetSession(session)
		if err := user.Login(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) startAdFarm(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers []int `json:"workers"`
	}](w, r)
	if !ok {
		return
	}

	for _, worker := range h.toWorkers(data.Workers) {
		go func() {
			if err := h.manager.AdFarm(worker); err != nil {
				h.error(err)
			}
		}()
	}
}

func (h *Handler) startMissionFarm(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers []int `json:"workers"`
	}](w, r)
	if !ok {
		return
	}

	for _, worker := range h.toWorkers(data.Workers) {
		go func() {
			if err := h.manager.MissionFarm(worker); err != nil {
				h.error(err)
			}
		}()
	}
}

func (h *Handler) transfer(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers   []int  `json:"workers"`
		Recipient string `json:"recipient"`
		Amount    int    `json:"amount"`
	}](w, r)
	if !ok {
		return
	}

	recipient := strings.ToLower(strings.TrimSpace(data.Recipient))
	if recipient == "" {
		h.error(errors.New("enter a recipient"))
		return
	}
	if data.Amount <= 1 {
		h.error(errors.New("transfer amount <= 0"))
		return
	}

	sources := h.toWorkers(data.Workers)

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
			if err := h.manager.Transfer(src.ID, dst.ID, data.Amount); err != nil {
				h.error(err)
			}
			continue
		}

		amount := min(data.Amount, src.User().Data().Bux)
		if amount <= 0 {
			continue
		}

		if _, err := src.User().SendBux(recipient, amount); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) updateWorkers(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers []int `json:"workers"`
	}](w, r)
	if !ok {
		return
	}

	for _, worker := range h.toWorkers(data.Workers) {
		if err := worker.User().Update(); err != nil {
			h.error(err)
		}
	}
}

func (h *Handler) removeWorkers(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers []int `json:"workers"`
	}](w, r)
	if !ok {
		return
	}

	for _, worker := range h.toWorkers(data.Workers) {
		h.manager.RemoveWorker(worker.ID)
	}
}

func (h *Handler) reauthWorkers(w http.ResponseWriter, r *http.Request) {
	data, ok := h.asJSON[struct {
		Workers []int `json:"workers"`
	}](w, r)
	if !ok {
		return
	}

	for _, worker := range h.toWorkers(data.Workers) {
		if err := worker.User().Login(); err != nil {
			h.error(err)
		}
	}
}
