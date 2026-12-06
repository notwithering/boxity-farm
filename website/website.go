package website

import (
	_ "embed"
	"html/template"
	"main/api"
	"main/farm"
	"net/http"
	"strconv"
	"strings"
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
	manager *farm.Manager
}

func NewHandler(manager *farm.Manager) *Handler {
	return &Handler{manager: manager}
}

type page struct {
	Errors  []string
	Workers []pageWorker
}

type pageWorker struct {
	Username string
	Image    string
	Bux      int
	Status   uint8
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	var data page
	addErr := func(s string) {
		data.Errors = append(data.Errors, s)
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			addErr(err.Error())
			goto render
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

				if workerId >= len(h.manager.Workers) {
					continue
				}

				worker := h.manager.Workers[workerId]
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
				if err := w.LoginGuest(); err != nil {
					addErr(err.Error())
				}
			}
		case "start_farm":
			for _, worker := range selectedWorkers() {
				go worker.StartFarming()
			}
		case "transfer":
			recipient := strings.ToLower(r.FormValue("transfer_recipient"))
			amount, _ := strconv.Atoi(r.FormValue("transfer_amount"))
			if amount < 1 {
				addErr("amount not")
				goto render
			}

			var trades []api.Trade
			var senders []*farm.Worker

			for _, worker := range selectedWorkers() {
				if strings.ToLower(worker.User.Username) == recipient {
					continue
				}

				if amount > worker.Bux {
					amount = worker.Bux
				}

				trade, err := worker.SendBux(recipient, amount)
				if err != nil {
					addErr(err.Error())
				}

				trades = append(trades, trade)
				senders = append(senders, worker)
			}

			for _, worker := range h.manager.Workers {
				if strings.ToLower(worker.User.Username) == recipient {
					for i, trade := range trades {
						if trade.Receiver.Username == worker.User.Username {
							if err := worker.AcceptTrade(trade.ID); err != nil {
								addErr(err.Error())
							}

							sender := senders[i]
							sender.Bux -= amount
						}
					}

					break
				}
			}
		default:
			addErr("unknown action: " + action)
		}
	}

render:

	for _, w := range h.manager.Workers {
		data.Workers = append(data.Workers, pageWorker{
			Username: w.User.Username,
			Image:    w.User.ProfilePicture,
			Bux:      w.Bux,
			Status:   w.Status,
		})
	}

	err := indexTmpl.Execute(w, data)
	if err != nil {
		panic(err)
	}
}
