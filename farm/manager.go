package farm

import "context"

type Manager struct {
	nextId  int
	ctx     context.Context
	Workers []*Worker
}

func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx: ctx,
	}
}

func (m *Manager) NewWorker() *Worker {
	w := NewWorker(m.nextId, m.ctx)
	m.nextId++
	m.Workers = append(m.Workers, w)
	go w.run()
	return w
}

func (m *Manager) RemoveWorker(id int) {
	for i, worker := range m.Workers {
		if worker.ID == id {
			m.Workers = append(m.Workers[:i], m.Workers[i+1:]...)
			break
		}
	}
}

func (m *Manager) Transfer(src, dst, amount int) error {
	srcWorker := m.Workers[src]
	srcUser := srcWorker.User()

	dstWorker := m.Workers[dst]
	dstUser := dstWorker.User()

	if amount > srcUser.Bux {
		amount = srcUser.Bux
	}

	trade, err := srcWorker.SendBux(dstUser.Username, amount)
	if err != nil {
		return err
	}

	if err := dstWorker.AcceptTrade(trade.ID); err != nil {
		return err
	}

	srcWorker.mu.Lock()
	srcWorker.user.Bux -= amount
	srcWorker.mu.Unlock()

	return nil
}

func (m *Manager) GetWorker(id int) *Worker {
	return m.Workers[id]
}

func (m *Manager) NumWorkers() int {
	return len(m.Workers)
}
