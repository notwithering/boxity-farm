package farm

import (
	"errors"
	"fmt"
	"main/api"
	"maps"
	"path"
	"slices"
	"strconv"
	"sync"
	"time"
)

var errNotApplicable = errors.New("not applicable")

var missionFuncs = map[string]func(m *Manager, w *Worker, num int) error{
	"follow-*-people": func(m *Manager, w *Worker, num int) error {
		targets := m.workersAfter(w.ID, num)
		if len(targets) < num {
			return errNotApplicable
		}

		for _, target := range targets {
			if err := w.FollowUser(target.User().ID); err != nil {
				return err
			}
		}

		return nil
	},
	"add-*-friend": func(m *Manager, w *Worker, num int) error {
		targets := m.workersAfter(w.ID, num)
		if len(targets) < num {
			return errNotApplicable
		}

		for _, target := range targets {
			if err := m.Connect(w.ID, target.ID); err != nil {
				return err
			}
		}

		return nil
	},
	"send-*-messages": func(m *Manager, w *Worker, num int) error {
		targets := m.workersAfter(w.ID, 1)
		if len(targets) < 1 {
			return errNotApplicable
		}
		target := targets[0]

		for i := range num {
			if _, err := w.NewMessage(target.User().ID, strconv.Itoa(i+1)); err != nil {
				return err
			}
		}

		return nil
	},
}

const (
	MissionFarmStatusNotRunning uint8 = iota
	MissionFarmStatusRunning
)

func (m *Manager) MissionFarm(w *Worker) error {
	w.mu.Lock()
	if w.missionFarmStatus != MissionFarmStatusNotRunning {
		w.mu.Unlock()
		return nil
	}
	w.missionFarmStatus = MissionFarmStatusRunning
	w.mu.Unlock()

	defer func() {
		w.setMissionFarmStatus(MissionFarmStatusNotRunning)
	}()

	return m.missionFarm(w)
}

func (m *Manager) missionFarm(w *Worker) error {
	missions, err := w.getMissionsFlat()
	if err != nil {
		return err
	}

	var (
		mu      sync.Mutex
		pending = map[string]struct{}{}
	)

	drop := func(id string) {
		mu.Lock()
		delete(pending, id)
		mu.Unlock()
	}

	for _, mission := range missions {
		if mission.Completed {
			continue
		}

		for pattern, fn := range missionFuncs {

			matched, _ := path.Match(pattern, mission.Slug)
			if !matched {
				continue
			}

			mu.Lock()
			pending[mission.ID] = struct{}{}
			mu.Unlock()

			go func() {
				fmt.Println(mission.Target)
				if err := fn(m, w, mission.Target); err != nil {
					if !errors.Is(err, errNotApplicable) {
						w.log(err)
					}
					drop(mission.ID)
				}
			}()

			break
		}
	}

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		mu.Lock()
		remaining := len(pending)
		mu.Unlock()
		if remaining == 0 {
			return nil
		}

		select {
		case <-m.ctx.Done():
			return nil
		case <-ticker.C:
			missions, err := w.getMissionsFlat()
			if err != nil {
				return err
			}

			for _, mission := range missions {
				mu.Lock()
				_, tracked := pending[mission.ID]
				mu.Unlock()
				if !tracked {
					continue
				}

				if mission.Claimed {
					drop(mission.ID)
					continue
				}

				if mission.Completed {
					if _, err := w.ClaimMission(mission.ID); err != nil {
						return err
					}
					drop(mission.ID)
				}
			}
		}
	}
}

func (w *Worker) MissionFarmStatus() uint8 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.missionFarmStatus
}

func (w *Worker) setMissionFarmStatus(status uint8) {
	w.mu.Lock()
	w.missionFarmStatus = status
	w.mu.Unlock()
}

func (w *Worker) getMissionsFlat() ([]api.Mission, error) {
	missions, err := api.GetMissions(w.Context())
	if err != nil {
		return nil, err
	}

	var flat []api.Mission

	flat = append(flat, missions.Daily...)
	flat = append(flat, missions.Weekly...)
	flat = append(flat, missions.Seasonal...)

	return flat, nil
}

func (m *Manager) workersAfter(id, n int) []*Worker {
	if n <= 0 {
		return nil
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	ids := slices.Sorted(maps.Keys(m.workers))

	i, _ := slices.BinarySearch(ids, id)
	if i < len(ids) && ids[i] == id {
		ids = slices.Delete(ids, i, i+1)
	}
	if len(ids) == 0 {
		return nil
	}

	n = min(n, len(ids))
	out := make([]*Worker, n)
	for k := range out {
		out[k] = m.workers[ids[(i+k)%len(ids)]]
	}
	return out
}
