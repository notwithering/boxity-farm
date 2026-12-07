package farm

import (
	"context"
	"fmt"
	"main/api"
	"sync"
	"time"
)

const (
	WorkerStatusIdle uint8 = iota
	WorkerStatusWatching
	WorkerStatusWaiting
)

type Worker struct {
	ID int
	mu sync.RWMutex

	ctx      api.Context
	user     api.User
	bux      int
	loggedIn bool
	status   uint8
	farming  bool
}

func NewWorker(id int, ctx context.Context) *Worker {
	return &Worker{
		ID: id,
		ctx: api.Context{
			Context: ctx,
		},
	}
}

func (w *Worker) run() {
	for {
		select {
		case <-w.Context().Context.Done():
			return
		case <-time.Tick(13 * time.Minute):
			w.mu.RLock()
			loggedIn := w.loggedIn
			w.mu.RUnlock()

			if !loggedIn {
				continue
			}

			if err := w.Login(); err != nil {
				w.log(err)
			}
		}
	}
}

func (w *Worker) Bux() int {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.bux
}

func (w *Worker) SetBux(n int) {
	w.mu.Lock()
	w.bux = n
	w.mu.Unlock()
}

func (w *Worker) AddBux(n int) {
	w.mu.Lock()
	w.bux += n
	w.mu.Unlock()
}

func (w *Worker) Context() api.Context {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.ctx
}

func (w *Worker) Status() uint8 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.status
}

func (w *Worker) SetStatus(status uint8) {
	w.mu.Lock()
	w.status = status
	w.mu.Unlock()
}

func (w *Worker) User() api.User {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.user
}

func (w *Worker) sleep(d time.Duration) bool {
	select {
	case <-w.Context().Context.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (w *Worker) log(a ...any) {
	fmt.Printf("[worker %d] ", w.ID)
	fmt.Println(a...)
}

func (w *Worker) Login() error {
	data, err := api.Bootstrap(w.Context())
	if err != nil {
		return err
	}

	w.mu.Lock()
	if data.Session != "" {
		w.ctx.Session = data.Session
	}
	w.ctx.AccessToken = data.Principal.AccessToken
	w.user = data.Principal.User
	w.loggedIn = true
	w.mu.Unlock()

	return nil
}

func (w *Worker) Reward() (api.RewardClaimData, error) {
	startData, err := api.RewardStart(w.Context())
	if err != nil {
		return api.RewardClaimData{}, err
	}

	if w.sleep(time.Duration(startData.MinWatchSec)*time.Second + 500*time.Millisecond) {
		return api.RewardClaimData{}, context.Canceled
	}

	claimData, err := api.RewardClaim(w.Context(), startData.Ticket)
	if err != nil {
		return api.RewardClaimData{}, err
	}

	w.SetBux(claimData.Bux)
	return claimData, nil
}

func (w *Worker) SendBux(username string, amount int) (api.Trade, error) {
	return api.MakeTrade(w.Context(), api.TradeRequest{
		RecieverUsername: username,
		SenderBux:        amount,
	})
}

func (w *Worker) AcceptTrade(id string) error {
	trade, err := api.RespondTrade(w.Context(), id, true)
	if err != nil {
		return err
	}

	w.AddBux(trade.SenderBux)
	return nil
}

func (w *Worker) Update() error {
	user, err := api.GetUserMe(w.Context())
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.user = user
	w.bux = user.Bux
	w.mu.Unlock()

	return nil
}
