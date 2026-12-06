package farm

import (
	"context"
	"errors"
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
	ID   int
	Cmds chan func(*State)
}

type State struct {
	Ctx      api.Context
	User     api.User
	Bux      int
	LoggedIn bool
	Status   uint8
	Farming  bool
}

func NewWorker(id int) *Worker {
	return &Worker{
		ID:   id,
		Cmds: make(chan func(*State)),
	}
}

func (w *Worker) run(ctx context.Context) {
	s := &State{
		Ctx: api.Context{
			Context: ctx,
		},
	}

	go func() {
		for range time.Tick(13 * time.Minute) {
			if !s.LoggedIn {
				continue
			}

			if err := w.Login(); err != nil {
				w.log(err)
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case fn := <-w.Cmds:
			fn(s)
		}
	}
}

func (w *Worker) Bux() int {
	res := make(chan int, 1)
	w.Cmds <- func(s *State) {
		res <- s.Bux
	}
	return <-res
}

func (w *Worker) SetBux(n int) {
	w.Cmds <- func(s *State) {
		s.Bux = n
	}
}

func (w *Worker) Context() api.Context {
	res := make(chan api.Context, 1)
	w.Cmds <- func(s *State) {
		res <- s.Ctx
	}
	return <-res
}

func (w *Worker) Status() uint8 {
	res := make(chan uint8, 1)
	w.Cmds <- func(s *State) {
		res <- s.Status
	}
	return <-res
}

func (w *Worker) SetStatus(status uint8) {
	w.Cmds <- func(s *State) {
		s.Status = status
	}
}

func (w *Worker) User() api.User {
	res := make(chan api.User, 1)
	w.Cmds <- func(s *State) {
		res <- s.User
	}
	return <-res
}

var ErrAlreadyFarming = errors.New("already farming")

func (w *Worker) StartFarming() error {
	claimed := make(chan bool, 1)

	w.Cmds <- func(s *State) {
		if s.Farming {
			claimed <- false
			return
		}
		s.Farming = true
		claimed <- true
	}

	if !<-claimed {
		return ErrAlreadyFarming
	}

	defer func() {
		select {
		case w.Cmds <- func(s *State) {
			s.Farming = false
		}:
		case <-w.Context().Context.Done():
		}
	}()

	return w.farmLoop()
}

func (w *Worker) farmLoop() error {
	defer w.SetStatus(WorkerStatusIdle)

	for {
		select {
		case <-w.Context().Context.Done():
			return nil
		default:
			w.SetStatus(WorkerStatusWatching)

			claimData, err := w.Reward()
			if err != nil {
				return err
			}

			if claimData.RemainingToday <= 0 {
				break
			}

			w.SetStatus(WorkerStatusWaiting)

			if w.sleep(time.Until(claimData.NextAt) + 500*time.Millisecond) {
				return nil
			}
		}
	}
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

	w.Cmds <- func(s *State) {
		if data.Session != "" {
			s.Ctx.Session = data.Session
		}
		s.Ctx.AccessToken = data.Principal.AccessToken
		s.User = data.Principal.User
		s.LoggedIn = true
	}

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

	w.Cmds <- func(s *State) {
		s.Bux += trade.SenderBux
	}
	return nil
}
