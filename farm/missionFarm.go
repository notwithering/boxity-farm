package farm

import (
	"errors"
	"main/api"
	"time"
)

const (
	addFriendMission    string = "6a0616b7266167017e42e8d1"
	followFriendSlug    string = "follow-3-people"
	followFriendMission string = "6a0616b7266167017e42e8d1"
)

var users = []string{"6b13642f66404dc851c72d9d", "6af6146cb609bb3e6c62b8fd", "6afc6b2a89a812ab83e1d350"}

func (m *Manager) MissionFarm(w *Worker) error {
	w.mu.RLock()
	if w.missionFarming {
		w.mu.RUnlock()
		return nil
	}
	w.mu.RUnlock()

	w.mu.Lock()
	w.missionFarming = true
	w.mu.Unlock()

	defer func() {
		w.mu.Lock()
		w.missionFarming = true
		w.mu.Unlock()
	}()

	return m.missionFarmLoop(w)
}

func (m *Manager) missionFarmLoop(w *Worker) error {
	numWorkers := m.NumWorkers()
	if numWorkers <= 3 {
		return errors.New("not enough workers: needs over 3")
	}

	for i := range 3 {
		nextWorker, ok := m.GetWorker((w.ID + i + 1) % numWorkers)
		if !ok {
			return errors.New("worker doesnt exist")
		}

		err := w.FollowUser(nextWorker.User().ID)
		if err != nil {
			return err
		}
	}

poll:
	for range time.Tick(time.Second) {
		missions, err := api.GetMissions(w.Context())
		if err != nil {
			return err
		}

		for _, mission := range missions.Weekly {
			if mission.Slug == followFriendSlug && mission.Completed {
				break poll
			}
		}
	}

	claim, err := api.ClaimMission(w.Context(), followFriendMission)
	if err != nil {
		return err
	}

	w.mu.Lock()
	w.user.Bux = claim.NewBux
	w.mu.Unlock()

	return nil
	//doto add a friend
}

func (w *Worker) MissionFarmStatus() uint8 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.missionFarmStatus
}

func (w *Worker) SetMissionFarmStatus(status uint8) {
	w.mu.Lock()
	w.missionFarmStatus = status
	w.mu.Unlock()
}
