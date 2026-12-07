package farm

import "context"

type Manager struct {
	ctx     context.Context
	Workers []*Worker
}

func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx: ctx,
	}
}

func (m *Manager) NewWorker() *Worker {
	w := NewWorker(len(m.Workers), m.ctx)
	m.Workers = append(m.Workers, w)
	go w.run()
	return w
}
