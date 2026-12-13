package farm

import (
	"errors"
	"main/boxity/api"
	"maps"
	"path"
	"slices"
	"strconv"
	"sync"
)

var errNotApplicable = errors.New("not applicable")

var missionFuncs = map[string]func(m *Manager, w *Worker, num int) error{
	"follow-*-people": func(m *Manager, w *Worker, num int) error {
		following, err := w.User().GetFollowing()
		if err != nil {
			return err
		}
		followingMap := usersToTruthTable(following)

		targets := m.workersAfter(w.ID, num, func(w *Worker) bool {
			return !followingMap[w.User().Data().ID]
		})
		if len(targets) < num {
			return errNotApplicable
		}

		for _, target := range targets {
			if err := w.User().FollowUser(target.User().Data().ID); err != nil {
				return err
			}
		}

		return nil
	},
	"add-*-friend": func(m *Manager, w *Worker, num int) error {
		friends, err := w.User().GetConnections()
		if err != nil {
			return err
		}
		friendMap := usersToTruthTable(friends)

		targets := m.workersAfter(w.ID, num, func(w *Worker) bool {
			return !friendMap[w.User().Data().ID]
		})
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
		targets := m.workersAfter(w.ID, 1, func(w *Worker) bool {
			return true
		})
		if len(targets) < 1 {
			return errNotApplicable
		}
		target := targets[0]

		for i := range num {
			if _, err := w.User().NewMessage(target.User().Data().ID, strconv.Itoa(i+1)); err != nil {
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

	var wg sync.WaitGroup

	for _, mission := range missions {
		if mission.Completed {
			continue
		}

		for pattern, fn := range missionFuncs {
			matched, _ := path.Match(pattern, mission.Slug)
			if !matched {
				continue
			}

			wg.Go(func() {
				if err := fn(m, w, mission.Target); err != nil {
					if errors.Is(err, errNotApplicable) {
						return
					}

					w.log(err)
					return
				}

				if _, err := w.User().ClaimMission(mission.ID); err != nil {
					w.log(err)
					return
				}
			})

			break
		}
	}

	wg.Wait()

	return nil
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
	missions, err := w.User().GetMissions()
	if err != nil {
		return nil, err
	}

	var flat []api.Mission

	flat = append(flat, missions.Daily...)
	flat = append(flat, missions.Weekly...)
	flat = append(flat, missions.Seasonal...)

	return flat, nil
}

func (m *Manager) workersAfter(id, n int, cond func(*Worker) bool) []*Worker {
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
		w := m.workers[ids[(i+k)%len(ids)]]
		if !cond(w) {
			continue
		}

		out[k] = w
	}
	return out
}

func usersToTruthTable(users []api.User) map[string]bool {
	m := make(map[string]bool, len(users))
	for _, user := range users {
		m[user.ID] = true
	}
	return m
}
