package farm

import (
	"context"
	"fmt"
	"main/api"
	"time"
)

const (
	WorkerStatusIdle uint8 = iota
	WorkerStatusWatching
	WorkerStatusWaiting
)

type Worker struct {
	ID       int
	Ctx      api.Context
	User     api.User
	Bux      int
	LoggedIn bool
	Status   uint8
	Farming  bool
}

func NewWorker(id int, ctx context.Context) *Worker {
	return &Worker{
		ID: id,
		Ctx: api.Context{
			Context: ctx,
		},
	}
}

func (w *Worker) StartFarming() error {
	if w.Farming {
		return nil
	}
	w.Farming = true

	defer func() {
		w.Status = WorkerStatusIdle
	}()

	for {
		select {
		case <-w.Ctx.Context.Done():
			return nil
		default:
			w.Status = WorkerStatusWatching

			claimData, err := w.Reward()
			if err != nil {
				return err
			}

			if claimData.RemainingToday <= 0 {
				break
			}

			w.Status = WorkerStatusWaiting

			if w.sleep(time.Until(claimData.NextAt) + 500*time.Millisecond) {
				return nil
			}
		}
	}
}

func (w *Worker) sleep(d time.Duration) bool {
	select {
	case <-w.Ctx.Context.Done():
		return true
	case <-time.After(d):
		return false
	}
}

func (w *Worker) log(a ...any) {
	fmt.Printf("[worker %d] ", w.ID)
	fmt.Println(a...)
}

func (w *Worker) LoginGuest() error {
	data, err := api.Bootstrap(w.Ctx)
	if err != nil {
		return err
	}
	if data.Session == "" {
		return fmt.Errorf("no session")
	}
	w.Ctx.Session = data.Session

	w.Ctx.AccessToken = data.Principal.AccessToken
	w.User = data.Principal.User
	w.LoggedIn = true

	return nil
}

func (w *Worker) Reward() (api.RewardClaimData, error) {
	startData, err := api.RewardStart(w.Ctx)
	if err != nil {
		return api.RewardClaimData{}, err
	}

	if w.sleep(time.Duration(startData.MinWatchSec)*time.Second + time.Millisecond*500) {
		return api.RewardClaimData{}, context.Canceled
	}

	claimData, err := api.RewardClaim(w.Ctx, startData.Ticket)
	if err != nil {
		return api.RewardClaimData{}, err
	}

	w.Bux = claimData.Bux

	return claimData, nil
}

func (w *Worker) SendBux(username string, amount int) (api.Trade, error) {
	trade, err := api.MakeTrade(w.Ctx, api.TradeRequest{
		RecieverUsername: username,
		SenderBux:        amount,
	})
	if err != nil {
		return api.Trade{}, err
	}

	return trade, nil
}

func (w *Worker) AcceptTrade(id string) error {
	trade, err := api.RespondTrade(w.Ctx, id, true)
	if err != nil {
		return err
	}

	w.Bux += trade.SenderBux
	return nil
}

func (w *Worker) AcceptAllTrades() error {
	trades, err := api.GetTrades(w.Ctx)
	if err != nil {
		return err
	}

	for _, trade := range trades {
		trade, err := api.RespondTrade(w.Ctx, trade.ID, true)
		if err != nil {
			w.log(err)
		} else {
			w.Bux += trade.SenderBux
		}
	}

	return nil
}
