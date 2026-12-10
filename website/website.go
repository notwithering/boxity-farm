package website

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"main/farm"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

var (
	//go:embed index.html
	indexHTML string
	indexTmpl *template.Template
)

func init() {
	var err error
	indexTmpl, err = template.New("index").Parse(indexHTML)
	if err != nil {
		panic(err)
	}
}

type Handler struct {
	mutex   sync.Mutex
	manager *farm.Manager
	errors  []error
}

func NewHandler(manager *farm.Manager) *Handler {
	return &Handler{manager: manager}
}

type page struct {
	Errors  []error
	Workers []pageWorker
	Total   pageWorker
}

type pageWorker struct {
	ID                int
	LoggedIn          bool
	Username          string
	Image             string
	Bux               int
	AdFarmStatus      uint8
	MissionFarmStatus uint8
}

func (h *Handler) error(e error) {
	h.mutex.Lock()
	h.errors = append(h.errors, e)
	h.mutex.Unlock()
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method == http.MethodPost {
		defer http.Redirect(w, r, "/", http.StatusSeeOther)

		if err := r.ParseForm(); err != nil {
			h.error(err)
			return
		}
		action := r.FormValue("action")

		selectedWorkers := func() []*farm.Worker {
			workers := r.Form["worker"]
			var arr []*farm.Worker

			for _, workerIdStr := range workers {
				workerId, err := strconv.Atoi(workerIdStr)
				if err != nil {
					continue
				}

				worker, ok := h.manager.GetWorker(workerId)
				if !ok {
					continue
				}

				arr = append(arr, worker)
			}

			return arr
		}

		switch action {
		case "new_worker":
			amount, _ := strconv.Atoi(r.FormValue("new_worker_amount"))
			amount = max(amount, 1)

			for range amount {
				w := h.manager.NewWorker()
				if err := w.Login(); err != nil {
					h.error(err)
				}
			}
		case "start_ad_farm":
			for _, worker := range selectedWorkers() {
				go func() {
					if err := h.manager.AdFarm(worker); err != nil {
						h.error(err)
					}
				}()
			}
		case "stop_ad_farm":
			h.error(errors.New("not impl"))
			return
		case "start_mission_farm":
			for _, worker := range selectedWorkers() {
				go func() {
					if err := h.manager.MissionFarm(worker); err != nil {
						h.error(err)
					}
				}()
			}
		case "transfer":
			recipient := strings.ToLower(r.FormValue("transfer_recipient"))
			amount, _ := strconv.Atoi(r.FormValue("transfer_amount"))
			if amount < 1 {
				h.error(errors.New("amount not good"))
				return
			}

			var dstWorker *farm.Worker

			for worker := range h.manager.Workers() {
				if strings.ToLower(worker.User().Username) == recipient {
					dstWorker = worker
					break
				}
			}

			for _, srcWorker := range selectedWorkers() {
				if strings.ToLower(srcWorker.User().Username) == recipient {
					continue
				}

				if dstWorker != nil {
					if err := h.manager.Transfer(srcWorker.ID, dstWorker.ID, amount); err != nil {
						h.error(err)
					}
				} else {
					srcUser := srcWorker.User()

					if amount > srcUser.Bux {
						amount = srcUser.Bux
					}

					_, err := srcWorker.SendBux(recipient, amount)
					if err != nil {
						h.error(err)
					}
				}
			}
		case "clear_errors":
			h.mutex.Lock()
			h.errors = []error{}
			h.mutex.Unlock()
		case "update":
			for _, worker := range selectedWorkers() {
				if err := worker.Update(); err != nil {
					h.error(err)
				}
			}
		case "remove":
			for _, worker := range selectedWorkers() {
				h.manager.RemoveWorker(worker.ID)
			}
		case "pressed_enter":
			h.error(errors.New("dont use enter to submit ok"))
		case "reauth":
			for _, worker := range selectedWorkers() {
				if err := worker.Login(); err != nil {
					h.error(err)
				}
			}
		default:
			h.error(fmt.Errorf("unknown action: %s", action))
		}

		return
	}

	data := page{
		Errors: h.errors,
	}

	for w := range h.manager.Workers() {
		user := w.User()

		profilePicture := user.ProfilePicture
		if !strings.Contains(profilePicture, "://") {
			profilePicture = "https://static.bloxity.io/img" + profilePicture
		}

		data.Workers = append(data.Workers, pageWorker{
			ID:                w.ID,
			LoggedIn:          w.LoggedIn(),
			Image:             profilePicture,
			Username:          user.Username,
			Bux:               user.Bux,
			AdFarmStatus:      w.AdFarmStatus(),
			MissionFarmStatus: w.MissionFarmStatus(),
		})

		data.Total.Bux += user.Bux
	}

	err := indexTmpl.Execute(w, data)
	if err != nil {
		panic(err)
	}
}
