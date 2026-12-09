package farm

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"sync"
)

type Manager struct {
	mu      sync.RWMutex
	nextID  int
	ctx     context.Context
	workers map[int]*Worker
}

func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx:     ctx,
		workers: make(map[int]*Worker),
	}
}

func (m *Manager) NewWorker() *Worker {
	m.mu.Lock()
	defer m.mu.Unlock()

	w := NewWorker(m.nextID, m.ctx) // TODO: make child ctx
	m.nextID++
	m.workers[w.ID] = w
	go w.run()
	return w
}

func (m *Manager) RemoveWorker(id int) {
	m.mu.Lock()
	delete(m.workers, id)
	m.mu.Unlock()
	// FIXME: cant cancel worker ctx; leaks
}

func (m *Manager) GetWorker(id int) (*Worker, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	w, ok := m.workers[id]
	return w, ok
}

func (m *Manager) NumWorkers() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.workers)
}

func (m *Manager) Workers() iter.Seq[*Worker] {
	return func(yield func(*Worker) bool) {
		m.mu.RLock()
		ids := slices.Sorted(maps.Keys(m.workers))
		snapshot := make([]*Worker, len(ids))
		for i, id := range ids {
			snapshot[i] = m.workers[id]
		}
		m.mu.RUnlock()

		for _, w := range snapshot {
			if !yield(w) {
				return
			}
		}
	}
}

func (m *Manager) Transfer(src, dst, amount int) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if src == dst {
		return errors.New("cannot transfer to self")
	}

	srcWorker, ok := m.GetWorker(src)
	if !ok {
		return fmt.Errorf("source worker %d not found", src)
	}
	dstWorker, ok := m.GetWorker(dst)
	if !ok {
		return fmt.Errorf("destination worker %d not found", dst)
	}

	srcUser := srcWorker.User()
	dstUser := dstWorker.User()

	if amount > srcUser.Bux {
		amount = srcUser.Bux
	}

	trade, err := srcWorker.SendBux(dstUser.Username, amount)
	if err != nil {
		return err
	}

	if err := dstWorker.AcceptTrade(trade.ID); err != nil {
		// TODO: cancel trade
		return err
	}

	srcWorker.mu.Lock()
	srcWorker.user.Bux -= amount
	srcWorker.mu.Unlock()

	return nil
}

func (m *Manager) Connect(src, dst int) error {
	if src == dst {
		return errors.New("cannot connection request self")
	}

	srcWorker, ok := m.GetWorker(src)
	if !ok {
		return fmt.Errorf("source worker %d not found", src)
	}
	dstWorker, ok := m.GetWorker(dst)
	if !ok {
		return fmt.Errorf("destination worker %d not found", dst)
	}

	dstUser := dstWorker.User()

	if err := srcWorker.ConnectionRequestUser(dstUser.ID); err != nil {
		return err
	}

	reqs, err := dstWorker.GetConnectionRequests()
	if err != nil {
		return err
	}

	for _, request := range reqs.Incoming {
		if err := dstWorker.ConnectionAccept(request.ID); err != nil {
			// TODO: cancel request
			return err
		}
	}

	return nil
}
