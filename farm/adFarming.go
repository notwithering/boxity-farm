package farm

import (
	"errors"
	"time"
)

var ErrAlreadyFarming = errors.New("already farming")

func (w *Worker) StartAdFarming() error {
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

	return w.adFarmLoop()
}

func (w *Worker) adFarmLoop() error {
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
