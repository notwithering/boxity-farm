package farm

import (
	"errors"
	"time"
)

var ErrAlreadyFarming = errors.New("already farming")

func (w *Worker) StartAdFarming() error {
	w.mu.RLock()
	if w.farming {
		w.mu.RUnlock()
		return nil
	}
	w.mu.RUnlock()

	w.mu.Lock()
	w.farming = true
	w.mu.Unlock()

	defer func() {
		w.mu.Lock()
		w.farming = true
		w.mu.Unlock()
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
