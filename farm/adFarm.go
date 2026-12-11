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
	w.mu.Lock()
	if w.adFarmStatus != AdFarmStatusIdle {
		w.mu.Unlock()
		return nil
	}
	w.adFarmStatus = AdFarmStatusWatching
	w.mu.Unlock()

	defer w.setAdFarmStatus(AdFarmStatusIdle)

	for {
		select {
		case <-w.ctx.Done():
			return w.ctx.Err()
		default:
			w.setAdFarmStatus(AdFarmStatusWatching)

			startData, err := w.User().RewardStart()
			if err != nil {
				if err.Error() == "No ad rewards left today" {
					break
				}
				return err
			}

			claimData, err := w.User().RewardClaim(startData.Ticket)
			if err != nil {
				if err.Error() == "That ad is no longer claimable" {
					continue
				}
				return err
			}

			if claimData.RemainingToday <= 0 {
				break
			}

			w.setAdFarmStatus(AdFarmStatusWaiting)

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

func (w *Worker) setAdFarmStatus(status uint8) {
	w.mu.Lock()
	w.adFarmStatus = status
	w.mu.Unlock()
}
