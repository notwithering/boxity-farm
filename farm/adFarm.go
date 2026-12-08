package farm

import (
	"time"
)

const (
	AdFarmStatusIdle uint8 = iota
	AdFarmStatusWatching
	AdFarmStatusWaiting
)

func (m *Manager) AdFarm(w *Worker) error {
	w.mu.RLock()
	if w.adFarming {
		w.mu.RUnlock()
		return nil
	}
	w.mu.RUnlock()

	defer w.SetAdFarmStatus(AdFarmStatusIdle)

	for {
		select {
		case <-w.Context().Context.Done():
			return nil
		default:
			w.SetAdFarmStatus(AdFarmStatusWatching)

			claimData, err := w.Reward()
			if err != nil {
				return err
			}

			if claimData.RemainingToday <= 0 {
				break
			}

			w.SetAdFarmStatus(AdFarmStatusWaiting)

			if w.sleep(time.Until(claimData.NextAt) + 500*time.Millisecond) {
				return nil
			}
		}
	}
}

func (w *Worker) AdFarmStatus() uint8 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.adFarmStatus
}

func (w *Worker) SetAdFarmStatus(status uint8) {
	w.mu.Lock()
	w.adFarmStatus = status
	w.mu.Unlock()
}
